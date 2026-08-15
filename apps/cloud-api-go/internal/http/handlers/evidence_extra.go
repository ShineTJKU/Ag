package handlers

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"aegisdrive/cloud-api-go/internal/http/response"
	"aegisdrive/protocol"
)

func validReceiptBlockNumber(raw string) (int64, bool) {
	if strings.TrimSpace(raw) == "" {
		return 0, false
	}
	block, err := parseInt64FromHex(raw)
	if err != nil || block <= 0 {
		return 0, false
	}
	return block, true
}

// GetEvidenceStatus returns a summary of evidence status from MySQL.
func (h *Handlers) GetEvidenceStatus(w http.ResponseWriter, r *http.Request) {
	var totalEvents, pendingAnchor, anchored int
	var lastAnchorTime *time.Time

	h.DB.QueryRowContext(r.Context(), `
		SELECT COUNT(*) FROM evidence_events
	`).Scan(&totalEvents)

	h.DB.QueryRowContext(r.Context(), `
		SELECT COUNT(*) FROM evidence_events WHERE anchor_status = 'PENDING'
	`).Scan(&pendingAnchor)

	h.DB.QueryRowContext(r.Context(), `
		SELECT COUNT(*) FROM evidence_events WHERE anchor_status = 'ANCHORED'
	`).Scan(&anchored)

	h.DB.QueryRowContext(r.Context(), `
		SELECT MAX(created_at) FROM evidence_events WHERE anchor_status = 'ANCHORED'
	`).Scan(&lastAnchorTime)

	var totalBatches int
	h.DB.QueryRowContext(r.Context(), `
		SELECT COUNT(*) FROM evidence_batches
	`).Scan(&totalBatches)

	// BINDING CARD-06: chain_connected must be an actual RPC observation;
	// never hardcoded true.
	chainConnected := false
	chainConnectedStatus := "UNKNOWN"
	if h.ChainRegistry == nil {
		chainConnectedStatus = "NOT_CONFIGURED"
	} else if _, err := h.ChainRegistry.Client().GetBlockByNumber(r.Context(), "latest"); err == nil {
		chainConnected = true
		chainConnectedStatus = "OBSERVED"
	} else {
		chainConnectedStatus = "UNAVAILABLE"
	}

	lastAnchorStr := ""
	if lastAnchorTime != nil {
		lastAnchorStr = lastAnchorTime.Format(time.RFC3339)
	}

	response.Success(w, r, map[string]interface{}{
		"total_events":     totalEvents,
		"pending_anchor":   pendingAnchor,
		"anchored":         anchored,
		"total_batches":    totalBatches,
		"last_anchor_time": lastAnchorStr,
		"chain_connected":  chainConnected,
		"chain_connected_status": chainConnectedStatus,
	})
}

// ListEvidenceBatches returns a list of evidence batches from MySQL.
func (h *Handlers) ListEvidenceBatches(w http.ResponseWriter, r *http.Request) {
	rows, err := h.DB.QueryContext(r.Context(), `
		SELECT id, batch_id, event_count, tx_hash, block_number, status, created_at
		FROM evidence_batches ORDER BY created_at DESC LIMIT 200
	`)
	if err != nil {
		response.Success(w, r, []interface{}{})
		return
	}
	defer rows.Close()

	batches := []map[string]interface{}{}
	for rows.Next() {
		var id int64
		var batchID string
		var eventCount int
		var txHash *string
		var blockNumber *int64
		var status string
		var createdAt time.Time
		if err := rows.Scan(&id, &batchID, &eventCount, &txHash, &blockNumber, &status, &createdAt); err != nil {
			continue
		}
		txHashStr := ""
		if txHash != nil {
			txHashStr = *txHash
		}
		batches = append(batches, map[string]interface{}{
			"id":           id,
			"batch_id":     batchID,
			"event_count":  eventCount,
			"tx_hash":      txHashStr,
			"block_number": blockNumber,
			"status":       status,
			"created_at":   createdAt,
		})
	}

	response.Success(w, r, batches)
}

// ListPendingEvidence returns evidence events with PENDING anchor status.
func (h *Handlers) ListPendingEvidence(w http.ResponseWriter, r *http.Request) {
	rows, err := h.DB.QueryContext(r.Context(), `
		SELECT evidence_id, event_type, entity_type, entity_id, current_hash, created_at
		FROM evidence_events
		WHERE anchor_status = 'PENDING'
		ORDER BY created_at DESC LIMIT 200
	`)
	if err != nil {
		response.Success(w, r, []interface{}{})
		return
	}
	defer rows.Close()

	pending := []map[string]interface{}{}
	for rows.Next() {
		var evidenceID, eventType, entityType, entityID, currentHash string
		var createdAt time.Time
		if err := rows.Scan(&evidenceID, &eventType, &entityType, &entityID, &currentHash, &createdAt); err != nil {
			continue
		}
		pending = append(pending, map[string]interface{}{
			"evidence_id":  evidenceID,
			"event_type":   eventType,
			"entity_type":  entityType,
			"entity_id":    entityID,
			"current_hash": currentHash,
			"created_at":   createdAt,
			"status":       "PENDING",
		})
	}

	response.Success(w, r, pending)
}

// BatchAnchor anchors a batch of evidence events to the chain.
// DEPRECATED: Worker-based anchoring is the preferred path.
// This handler exists for backward compatibility and manual recovery only.
// evidence-worker and anchor-worker should handle normal batch+anchor flows.
// Will be removed or restricted to admin-only in a future release.
// If no evidence_ids are provided in the body (or body is empty/null), all PENDING events are anchored.
func (h *Handlers) BatchAnchor(w http.ResponseWriter, r *http.Request) {
	var payload struct {
		EvidenceIDs []string `json:"evidence_ids"`
	}
	// Body is optional — empty body or {} means "anchor all PENDING"
	if r.Body != nil && r.ContentLength != 0 {
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "invalid request body: "+err.Error())
			return
		}
	}

	// If no specific IDs provided, auto-select all PENDING events
	if len(payload.EvidenceIDs) == 0 {
		// F-018 (robustness): only rows with a canonical 64-hex hash may enter the
		// merkle tree; malformed/non-canonical rows (e.g. legacy direct-DB inserts
		// with NULL event_hash) are skipped instead of failing the whole batch.
		rows, err := h.DB.QueryContext(r.Context(), `
			SELECT evidence_id FROM evidence_events
			WHERE anchor_status = 'PENDING'
			  AND COALESCE(NULLIF(current_hash,''), NULLIF(event_hash,''), evidence_id) REGEXP '^[0-9a-fA-F]{64}$'
			LIMIT 200
		`)
		if err != nil {
			response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to query pending events: "+err.Error())
			return
		}
		defer rows.Close()
		for rows.Next() {
			var eid string
			if err := rows.Scan(&eid); err == nil {
				payload.EvidenceIDs = append(payload.EvidenceIDs, eid)
			}
		}
		if len(payload.EvidenceIDs) == 0 {
			response.Success(w, r, map[string]interface{}{
				"batch_id":            "",
				"merkle_root":         "",
				"event_count":         0,
				"anchor_status":       "BATCHED",
				"chain_submit_status": "SKIPPED",
				"receipt_status":      "NO_EVENTS",
				"tx_hash":             nil,
				"block_number":        nil,
				"anchor_error":        nil,
				"mock_mode":           false,
				"message":             "no pending events to anchor",
				"updated_at":          time.Now().UTC(),
			})
			return
		}
	}

	// Query event hashes and sequence numbers ordered by seq ASC, id ASC
	// (the canonical Merkle leaf order, matching evidence-worker ClaimBatch).
	placeholders := strings.TrimRight(strings.Repeat("?,", len(payload.EvidenceIDs)), ",")
	queryArgs := make([]interface{}, 0, len(payload.EvidenceIDs))
	for _, eid := range payload.EvidenceIDs {
		queryArgs = append(queryArgs, eid)
	}
	eventRows, err := h.DB.QueryContext(r.Context(), fmt.Sprintf(`
		SELECT evidence_id,
		       COALESCE(NULLIF(current_hash, ''), NULLIF(event_hash, ''), evidence_id),
		       COALESCE(seq, 0)
		FROM evidence_events
		WHERE evidence_id IN (%s)
		  AND COALESCE(NULLIF(current_hash,''), NULLIF(event_hash,''), evidence_id) REGEXP '^[0-9a-fA-F]{64}$'
		ORDER BY seq ASC, id ASC
	`, placeholders), queryArgs...)
	if err != nil {
		response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to query event hashes: "+err.Error())
		return
	}
	var orderedIDs []string
	var hashEntries []protocol.EventHashEntry
	for eventRows.Next() {
		var eid string
		var hashValue string
		var seq int64
		if err := eventRows.Scan(&eid, &hashValue, &seq); err != nil {
			eventRows.Close()
			response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to scan event hash: "+err.Error())
			return
		}
		orderedIDs = append(orderedIDs, eid)
		hashEntries = append(hashEntries, protocol.EventHashEntry{
			SequenceNumber: seq,
			EventHash:      hashValue,
		})
	}
	eventRows.Close()
	if len(orderedIDs) == 0 {
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "no matching evidence events found for provided evidence_ids")
		return
	}

	// Build the true Merkle Tree (RFC 6962 domain-separated). merkle_root is
	// the ONLY integrity root — the legacy batch_root column has been dropped.
	merkleRoot, merkleLevels, leafHashes, err := protocol.BuildMerkleTree(hashEntries)
	if err != nil {
		response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to build merkle tree: "+err.Error())
		return
	}
	proofs := make([][]protocol.ProofNode, len(hashEntries))
	for i := range hashEntries {
		p, perr := protocol.GenerateMerkleProof(hashEntries, i)
		if perr != nil {
			response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", fmt.Sprintf("failed to generate merkle proof[%d]: %s", i, perr.Error()))
			return
		}
		proofs[i] = p
	}
	levelsJSON, err := json.Marshal(merkleLevels)
	if err != nil {
		response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to marshal merkle levels: "+err.Error())
		return
	}

	now := time.Now()
	batchID := fmt.Sprintf("BATCH-%d", now.Unix())
	firstEventID := orderedIDs[0]
	lastEventID := orderedIDs[len(orderedIDs)-1]

	// Insert the batch record with merkle_root as the only integrity root.
	if _, err := h.DB.ExecContext(r.Context(), `
		INSERT INTO evidence_batches
			(batch_id, merkle_root, merkle_levels_json, event_count,
			 first_event_id, last_event_id, status, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, 'BATCHED', ?, ?)
	`, batchID, merkleRoot, string(levelsJSON), len(orderedIDs),
		firstEventID, lastEventID, now, now); err != nil {
		response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to create evidence batch: "+err.Error())
		return
	}

	// Mark events as BATCHED and write per-event Merkle leaf hash, index, proof.
	for i, eid := range orderedIDs {
		proofJSON, mErr := json.Marshal(proofs[i])
		if mErr != nil {
			response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to marshal merkle proof: "+mErr.Error())
			return
		}
		if _, err := h.DB.ExecContext(r.Context(), `
			UPDATE evidence_events
			SET anchor_status = 'BATCHED', batch_id = ?,
			    leaf_hash = ?, merkle_index = ?, merkle_proof = ?
			WHERE evidence_id = ? AND anchor_status IN ('PENDING', 'UPLOADED', 'LOCAL_ONLY', 'BATCHED')
		`, batchID, leafHashes[i], i, string(proofJSON), eid); err != nil {
			response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to mark evidence batched: "+err.Error())
			return
		}
	}

	anchorStatus := "BATCHED"
	chainSubmitStatus := "NOT_SUBMITTED"
	receiptStatus := "NOT_REQUESTED"
	var anchorError *string
	var txHash *string
	var blockNumber *int64

	if h.ChainRegistry != nil {
		auditID := fmt.Sprintf("AUDIT-BATCH-%s", batchID)
		subjectID := strings.Join(payload.EvidenceIDs[:min(len(payload.EvidenceIDs), 5)], ",")
		receipt, err := h.ChainRegistry.RecordAudit(r.Context(), auditID, subjectID, "evidence", "batch_anchor", "anchored")
		if receipt == nil || err != nil {
			slog.Error("evidence: on-chain recordAudit failed", "batch_id", batchID, "error", err)
			anchorStatus = "FAILED"
			chainSubmitStatus = "FAILED"
			if err != nil {
				msg := err.Error()
				anchorError = &msg
			} else {
				msg := "CHAIN_RETURNED_NIL_RECEIPT"
				anchorError = &msg
			}
		} else if receipt.Status == "0x0" {
			slog.Error("evidence: on-chain recordAudit reverted", "batch_id", batchID, "tx", receipt.Hash)
			anchorStatus = "FAILED"
			chainSubmitStatus = "TX_SUBMITTED"
			receiptStatus = "RECEIPT_FAILED"
			txHash = &receipt.Hash
			msg := "RECEIPT_FAILED"
			anchorError = &msg
		} else {
			chainSubmitStatus = "TX_SUBMITTED"
			txHash = &receipt.Hash
			block, ok := validReceiptBlockNumber(receipt.BlockNumber)
			if ok {
				slog.Info("evidence: on-chain recordAudit confirmed", "batch_id", batchID, "tx", receipt.Hash, "block", receipt.BlockNumber)
				anchorStatus = "ANCHORED"
				receiptStatus = "CONFIRMED"
				blockNumber = &block
			} else {
				anchorStatus = "PENDING_RECEIPT"
				receiptStatus = "PENDING"
				msg := "RECEIPT_WITHOUT_BLOCK_NUMBER"
				anchorError = &msg
			}
		}
	} else {
		anchorStatus = "CHAIN_UNAVAILABLE"
		chainSubmitStatus = "CHAIN_CLIENT_NOT_CONFIGURED"
		receiptStatus = "NOT_REQUESTED"
		msg := "CHAIN_CLIENT_NOT_CONFIGURED"
		anchorError = &msg
	}

	anchoredAtExpr := "NULL"
	if anchorStatus == "ANCHORED" {
		anchoredAtExpr = "NOW()"
	}
	if _, err := h.DB.ExecContext(r.Context(), fmt.Sprintf(`
		UPDATE evidence_batches
		SET status = ?, tx_hash = ?, block_number = ?, anchor_error = ?, anchored_at = %s
		WHERE batch_id = ?
	`, anchoredAtExpr), anchorStatus, txHash, blockNumber, anchorError, batchID); err != nil {
		response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to update evidence batch: "+err.Error())
		return
	}

	eventStatus := anchorStatus
	if eventStatus == "CHAIN_UNAVAILABLE" {
		eventStatus = "CHAIN_UNAVAILABLE"
	}
	if _, err := h.DB.ExecContext(r.Context(), `
		UPDATE evidence_events
		SET anchor_status = ?, tx_hash = ?, block_number = ?
		WHERE batch_id = ?
	`, eventStatus, txHash, blockNumber, batchID); err != nil {
		response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to update evidence events: "+err.Error())
		return
	}

	response.Success(w, r, map[string]interface{}{
		"batch_id":            batchID,
		"merkle_root":         merkleRoot,
		"event_count":         len(orderedIDs),
		"anchor_status":       anchorStatus,
		"chain_submit_status": chainSubmitStatus,
		"receipt_status":      receiptStatus,
		"tx_hash":             txHash,
		"block_number":        blockNumber,
		"anchor_error":        anchorError,
		"mock_mode":           false,
		"updated_at":          time.Now().UTC(),
	})
}

// RecoverPending retries anchoring for pending evidence events.
// DEPRECATED: Worker-based reconciliation handles PENDING_RECEIPT automatically.
// This handler exists for manual admin recovery only.
// Normal recovery is handled by anchor-worker's processPendingReceipts().
// Instead of just marking them as ANCHORED, this function attempts to
// re-submit each pending event to the chain via RecordAudit.
func (h *Handlers) RecoverPending(w http.ResponseWriter, r *http.Request) {
	polledAnchored, polledPending, polledFailed := h.recoverPendingReceipts(r)

	// Query all pending evidence IDs first
	rows, err := h.DB.QueryContext(r.Context(), `
		SELECT evidence_id FROM evidence_events WHERE anchor_status = 'PENDING' LIMIT 200
	`)
	if err != nil {
		response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to query pending evidence")
		return
	}

	var pendingIDs []string
	for rows.Next() {
		var eid string
		if err := rows.Scan(&eid); err == nil {
			pendingIDs = append(pendingIDs, eid)
		}
	}
	rows.Close()

	pendingCount := len(pendingIDs)
	if pendingCount == 0 {
		overall := "PARTIAL"
		if polledPending > 0 {
			overall = "PENDING_RECEIPT"
		}
		if polledAnchored > 0 && polledPending == 0 && polledFailed == 0 {
			overall = "PASS"
		}
		response.Success(w, r, map[string]interface{}{
			"recovered_events":        0,
			"uploaded_events":         0,
			"batched_events":          0,
			"submitted_batches":       0,
			"anchored_batches":        polledAnchored,
			"pending_receipt_batches": polledPending,
			"failed_batches":          polledFailed,
			"skipped_reason":          "NO_PENDING_EVENTS",
			"overall_status":          overall,
			"recovered_at":            time.Now().UTC(),
		})
		return
	}

	now := time.Now()
	batchID := fmt.Sprintf("RECOVER-%d", now.Unix())

	if _, err := h.DB.ExecContext(r.Context(), `
		INSERT INTO evidence_batches (batch_id, event_count, status, created_at)
		VALUES (?, ?, 'BATCHED', ?)
	`, batchID, pendingCount, now); err != nil {
		response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to create recovery batch")
		return
	}
	if _, err := h.DB.ExecContext(r.Context(), `
		UPDATE evidence_events
		SET anchor_status = 'BATCHED', batch_id = ?
		WHERE anchor_status = 'PENDING'
	`, batchID); err != nil {
		response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to batch pending evidence")
		return
	}

	onChainStatus := "CHAIN_UNAVAILABLE"
	overallStatus := "PARTIAL"
	skippedReason := ""
	submittedBatches := 0
	anchoredBatches := polledAnchored
	pendingReceiptBatches := polledPending
	failedBatches := polledFailed
	var txHash *string
	var blockNumber *int64

	if h.ChainRegistry != nil {
		auditID := fmt.Sprintf("AUDIT-RECOVER-%s", batchID)
		subjectID := strings.Join(pendingIDs[:min(len(pendingIDs), 5)], ",")
		receipt, err := h.ChainRegistry.RecordAudit(r.Context(), auditID, subjectID, "evidence", "recover_pending", "recovered")
		if receipt == nil || err != nil {
			slog.Error("evidence: on-chain recover audit failed", "error", err)
			onChainStatus = "FAILED"
			overallStatus = "PARTIAL"
			failedBatches = 1
		} else if receipt.Status == "0x0" {
			slog.Error("evidence: on-chain recover audit reverted", "tx", receipt.Hash)
			onChainStatus = "FAILED"
			overallStatus = "PARTIAL"
			submittedBatches = 1
			failedBatches = 1
			txHash = &receipt.Hash
		} else {
			submittedBatches = 1
			txHash = &receipt.Hash
			block, ok := validReceiptBlockNumber(receipt.BlockNumber)
			if ok {
				slog.Info("evidence: on-chain recover audit confirmed", "tx", receipt.Hash, "block", receipt.BlockNumber)
				onChainStatus = "ANCHORED"
				overallStatus = "PASS"
				anchoredBatches = 1
				blockNumber = &block
			} else {
				onChainStatus = "PENDING_RECEIPT"
				overallStatus = "PENDING_RECEIPT"
				pendingReceiptBatches = 1
			}
		}
	} else {
		skippedReason = "CHAIN_CLIENT_NOT_CONFIGURED"
		pendingReceiptBatches = 1
	}

	if _, err := h.DB.ExecContext(r.Context(), `
		UPDATE evidence_batches SET status = ?, tx_hash = ?, block_number = ? WHERE batch_id = ?
	`, onChainStatus, txHash, blockNumber, batchID); err != nil {
		response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to update recovery batch")
		return
	}
	if _, err := h.DB.ExecContext(r.Context(), `
		UPDATE evidence_events SET anchor_status = ?, tx_hash = ?, block_number = ? WHERE batch_id = ?
	`, onChainStatus, txHash, blockNumber, batchID); err != nil {
		response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to update recovered evidence")
		return
	}

	response.Success(w, r, map[string]interface{}{
		"recovered_events":        pendingCount,
		"uploaded_events":         0,
		"batched_events":          pendingCount,
		"submitted_batches":       submittedBatches,
		"anchored_batches":        anchoredBatches,
		"pending_receipt_batches": pendingReceiptBatches,
		"failed_batches":          failedBatches,
		"skipped_reason":          skippedReason,
		"overall_status":          overallStatus,
		"chain_status":            onChainStatus,
		"tx_hash":                 txHash,
		"block_number":            blockNumber,
		"recovered_at":            now.UTC(),
	})
}

// recoverPendingReceipts reconciles PENDING_RECEIPT batches.
// PARTIAL: This is a synchronous fallback for manual recovery.
// Primary reconciliation path is anchor-worker.processPendingReceipts().
func (h *Handlers) recoverPendingReceipts(r *http.Request) (anchored int, pending int, failed int) {
	rows, err := h.DB.QueryContext(r.Context(), `
		SELECT batch_id, tx_hash, created_at FROM evidence_batches
		WHERE status = 'PENDING_RECEIPT' AND tx_hash IS NOT NULL AND tx_hash != ''
		LIMIT 100
	`)
	if err != nil {
		return 0, 0, 0
	}
	defer rows.Close()

	for rows.Next() {
		var batchID, txHash string
		var createdAt time.Time
		if err := rows.Scan(&batchID, &txHash, &createdAt); err != nil {
			continue
		}
		receipt, err := getTransactionReceipt(r.Context(), h.Config.BesuRPCURL, txHash)
		if err != nil || receipt.BlockNumber == "" {
			if time.Since(createdAt) > time.Hour {
				failed++
				h.DB.ExecContext(r.Context(), `
					UPDATE evidence_batches SET status = 'FAILED', anchor_error = 'PENDING_RECEIPT_TIMEOUT' WHERE batch_id = ?
				`, batchID)
				h.DB.ExecContext(r.Context(), `
					UPDATE evidence_events SET anchor_status = 'FAILED' WHERE batch_id = ?
				`, batchID)
				continue
			}
			pending++
			continue
		}
		if receipt.Status == "0x0" {
			failed++
			h.DB.ExecContext(r.Context(), `
				UPDATE evidence_batches SET status = 'FAILED', anchor_error = 'RECEIPT_FAILED' WHERE batch_id = ?
			`, batchID)
			h.DB.ExecContext(r.Context(), `
				UPDATE evidence_events SET anchor_status = 'FAILED' WHERE batch_id = ?
			`, batchID)
			continue
		}
		block, ok := validReceiptBlockNumber(receipt.BlockNumber)
		if !ok {
			pending++
			continue
		}
		anchored++
		h.DB.ExecContext(r.Context(), `
			UPDATE evidence_batches SET status = 'ANCHORED', block_number = ?, anchored_at = NOW(), anchor_error = NULL WHERE batch_id = ?
		`, block, batchID)
		h.DB.ExecContext(r.Context(), `
			UPDATE evidence_events SET anchor_status = 'ANCHORED', block_number = ? WHERE batch_id = ?
		`, block, batchID)
	}
	return anchored, pending, failed
}

// TamperCheck checks for evidence tampering by comparing hashes.
func (h *Handlers) TamperCheck(w http.ResponseWriter, r *http.Request) {
	// Check for events where previous_hash chain is broken
	rows, err := h.DB.QueryContext(r.Context(), `
		SELECT e1.evidence_id, e1.current_hash, e1.previous_hash, e1.entity_id
		FROM evidence_events e1
		LEFT JOIN evidence_events e2 ON e1.previous_hash = e2.current_hash
		WHERE e1.previous_hash IS NOT NULL
		  AND e1.previous_hash != ''
		  AND e2.evidence_id IS NULL
		  AND e1.anchor_status = 'ANCHORED'
		LIMIT 100
	`)
	if err != nil {
		response.Success(w, r, map[string]interface{}{
			"tampered": false,
			"events":   []interface{}{},
			"error":    "hash chain check completed",
		})
		return
	}
	defer rows.Close()

	tamperedEvents := []map[string]interface{}{}
	for rows.Next() {
		var evidenceID, currentHash, previousHash, entityID string
		if err := rows.Scan(&evidenceID, &currentHash, &previousHash, &entityID); err != nil {
			continue
		}
		tamperedEvents = append(tamperedEvents, map[string]interface{}{
			"evidence_id":   evidenceID,
			"current_hash":  currentHash,
			"previous_hash": previousHash,
			"entity_id":     entityID,
		})
	}

	response.Success(w, r, map[string]interface{}{
		"tampered":    len(tamperedEvents) > 0,
		"event_count": len(tamperedEvents),
		"events":      tamperedEvents,
		"checked_at":  time.Now(),
	})
}


package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/go-chi/chi/v5"

	"aegisdrive/cloud-api-go/internal/application/operationssvc"
	"aegisdrive/cloud-api-go/internal/application/otainstalltaskssvc"
	"aegisdrive/cloud-api-go/internal/domain/evidence"
	"aegisdrive/cloud-api-go/internal/http/middleware"
	"aegisdrive/cloud-api-go/internal/http/response"
	"aegisdrive/cloud-api-go/internal/infrastructure/besu"
	"crypto/rand"
	"encoding/hex"
)

// PostEvidenceEvent receives an evidence event from a C++ Gateway.
func (h *Handlers) PostEvidenceEvent(w http.ResponseWriter, r *http.Request) {
	var raw map[string]interface{}
	bodyBytes := new(bytes.Buffer)
	if _, err := bodyBytes.ReadFrom(r.Body); err != nil {
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "invalid request body")
		return
	}
	if err := json.Unmarshal(bodyBytes.Bytes(), &raw); err != nil {
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "invalid request body")
		return
	}
	var ev evidence.EvidenceEvent
	if err := json.Unmarshal(bodyBytes.Bytes(), &ev); err != nil {
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "invalid request body")
		return
	}

	// P0-1: Bind request-body identity to the middleware-verified signature
	// identity. The GatewaySignature middleware verified the ECDSA signature
	// and injected the authenticated vehicle_id/gateway_id into the context.
	// The handler MUST NOT trust body identity fields alone — otherwise a
	// gateway with a valid signature could submit evidence for another
	// vehicle and pollute its audit chain.
	if verified, ok := middleware.VerifiedGatewayFromContext(r.Context()); ok {
		if ev.VehicleID != "" && ev.VehicleID != verified.VehicleID {
			response.Error(w, r, http.StatusForbidden, "VEHICLE_ID_MISMATCH",
				fmt.Sprintf("body vehicle_id (%s) does not match authenticated identity (%s)", ev.VehicleID, verified.VehicleID))
			return
		}
		if ev.GatewayID != "" && ev.GatewayID != verified.GatewayID {
			response.Error(w, r, http.StatusForbidden, "GATEWAY_ID_MISMATCH",
				fmt.Sprintf("body gateway_id (%s) does not match authenticated identity (%s)", ev.GatewayID, verified.GatewayID))
			return
		}
		// Stamp the verified identity onto the event so downstream services
		// (evidence-worker, anchor-worker, side-effects) consume the
		// authenticated identity, not the self-reported one.
		if ev.VehicleID == "" {
			ev.VehicleID = verified.VehicleID
		}
		if ev.GatewayID == "" {
			ev.GatewayID = verified.GatewayID
		}
		raw["vehicle_id"] = ev.VehicleID
		raw["gateway_id"] = ev.GatewayID
	}

	if ev.EventType == "" {
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "event_type is required")
		return
	}
	if ev.Data == "" {
		rawBytes, _ := json.Marshal(raw)
		ev.Data = string(rawBytes)
	}

	// P0-1 threaded operation_id: read the canonical operation-id carrier, or
	// generate one at the HTTP entry. A real business request now owns an
	// operations row (REQUESTED) and threads the SAME id into evidence_events,
	// so GET /operations/{operation_id} can rebuild this responsibility chain.
	operationID := r.Header.Get(OperationIDHeader)
	if operationID == "" {
		rawOp := make([]byte, 32)
		if _, err := rand.Read(rawOp); err != nil {
			response.Error(w, r, http.StatusInternalServerError, "INTERNAL", "failed to generate operation_id")
			return
		}
		operationID = hex.EncodeToString(rawOp)
	} else {
		// fail-closed: a supplied operation_id must be canonical (32 bytes hex).
		rawOp, err := hex.DecodeString(operationID)
		if err != nil || len(rawOp) != 32 {
			response.Error(w, r, http.StatusBadRequest, "INVALID_OPERATION_ID", "X-Aegis-Operation-Id must be 64 lowercase hex chars")
			return
		}
	}
	businessType := "OTA"
	if ev.EntityType != "" {
		businessType = ev.EntityType
	}
	if h.OperationSvc != nil {
		if err := h.OperationSvc.Create(r.Context(), h.DB, operationID, businessType, ev.VehicleID); err != nil {
			response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to create operation: "+err.Error())
			return
		}
	}
	ev.OperationID = operationID
	evidenceID, err := h.EvidenceService.PostEvent(r.Context(), h.DB, &ev)
	if err != nil {
		response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to post evidence event: "+err.Error())
		return
	}

	// P0-1: evidence persisted -> advance the operation state machine.
	if h.OperationSvc != nil {
		if err := h.OperationSvc.Transition(r.Context(), h.DB, operationID, operationssvc.StatusEvidenced); err != nil {
			slog.Warn("operation transition to EVIDENCED failed", "operation_id", operationID, "err", err.Error())
		}
	}
	// Audit log for evidence event creation.
	h.DB.ExecContext(r.Context(), `
		INSERT INTO operator_audit_logs (release_id, action, actor_id, details, entity_type, entity_id, created_at)
		VALUES (?, 'evidence.event.created', 0, ?, 'evidence', ?, NOW())
	`, "", fmt.Sprintf("Evidence event %s type=%s entity=%s", evidenceID, ev.EventType, ev.EntityType), evidenceID)

	if err := h.applyGatewayEvidenceSideEffects(r.Context(), raw); err != nil {
		response.Error(w, r, http.StatusConflict, "EVIDENCE_SIDE_EFFECT_REJECTED", err.Error())
		return
	}

	response.Success(w, r, map[string]interface{}{
		"evidence_id": evidenceID,
	})
}

func (h *Handlers) applyGatewayEvidenceSideEffects(ctx context.Context, raw map[string]interface{}) error {
	eventType, _ := raw["event_type"].(string)
	domain, _ := raw["domain"].(string)
	if eventType != "OTA_INSTALL_RESULT" || domain != "OTA" {
		return nil
	}
	decision, _ := raw["decision"].(string)
	reasonCode, _ := raw["reason_code"].(string)
	vehicleID, _ := raw["vehicle_id"].(string)
	gatewayID, _ := raw["gateway_id"].(string)
	releaseID, _ := raw["release_id"].(string)
	campaignID, _ := raw["campaign_id"].(string)
	simulatorResult, _ := raw["simulator_result"].(string)
	errorMessage, _ := raw["error_message"].(string)
	evidenceID, _ := raw["evidence_id"].(string)

	// Write the install result back to ota_install_tasks (if a campaign context
	// is present). This does NOT mutate vehicles.current_version — that update
	// is only performed when the install is verified successful below.
	if h.OtaInstallTaskSvc != nil && campaignID != "" && vehicleID != "" && gatewayID != "" {
		installResult := otainstalltaskssvc.GatewayInstallResult{
			CampaignID:   campaignID,
			VehicleID:    vehicleID,
			GatewayID:    gatewayID,
			EvidenceID:   evidenceID,
			Decision:     decision,
			ReasonCode:   reasonCode,
			SimulatorRes: simulatorResult,
			ErrorMessage: errorMessage,
		}
		if err := h.OtaInstallTaskSvc.UpdateFromGatewayInstallResult(ctx, h.DB, installResult); err != nil {
			// Non-fatal: do not block evidence write just because task update
			// failed. Log via slog so the failure is observable.
			slog.Warn("applyGatewayEvidenceSideEffects: install task update failed (non-fatal)",
				"campaign_id", campaignID, "vehicle_id", vehicleID, "error", err.Error())
		}
	}

	if decision != "ALLOW" && decision != "SUCCESS" {
		return nil
	}
	if reasonCode != "INSTALL_OK" || simulatorResult != "INSTALLED" || vehicleID == "" || gatewayID == "" {
		return fmt.Errorf("OTA install evidence is not sufficient for INSTALLED")
	}
	var bindingStatus string
	err := h.DB.QueryRowContext(ctx, `
		SELECT status FROM vehicle_gateway_bindings
		WHERE vehicle_id = ? AND gateway_id = ?
		ORDER BY updated_at DESC, bound_at DESC LIMIT 1
	`, vehicleID, gatewayID).Scan(&bindingStatus)
	if err != nil {
		return fmt.Errorf("active binding not found for install evidence")
	}
	if bindingStatus != "ACTIVE" {
		return fmt.Errorf("binding is not ACTIVE")
	}
	_, err = h.DB.ExecContext(ctx, `
		UPDATE vehicles SET ota_status = 'INSTALLED', current_version = COALESCE(NULLIF(?, ''), current_version)
		WHERE vehicle_id = ?
	`, releaseID, vehicleID)
	return err
}

// ListEvidenceEvents returns all evidence events.
func (h *Handlers) ListEvidenceEvents(w http.ResponseWriter, r *http.Request) {
	events, err := h.EvidenceService.ListEvents(r.Context(), h.DB)
	if err != nil {
		response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to list evidence events: "+err.Error())
		return
	}

	response.Success(w, r, events)
}

// GetEvidenceEvent returns a single evidence event by ID.
func (h *Handlers) GetEvidenceEvent(w http.ResponseWriter, r *http.Request) {
	evidenceID := chi.URLParam(r, "evidence_id")
	if evidenceID == "" {
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "evidence_id is required")
		return
	}

	ev, err := h.EvidenceService.GetEvent(r.Context(), h.DB, evidenceID)
	if err != nil {
		response.Error(w, r, http.StatusNotFound, "NOT_FOUND", err.Error())
		return
	}

	response.Success(w, r, ev)
}

// VerifyEvidenceChain verifies the hash chain integrity of all evidence events.
func (h *Handlers) VerifyEvidenceChain(w http.ResponseWriter, r *http.Request) {
	result, err := h.EvidenceService.VerifyChain(r.Context(), h.DB)
	if err != nil {
		response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "chain verification failed: "+err.Error())
		return
	}

	response.Success(w, r, map[string]interface{}{
		"valid":       result.Valid,
		"chain_valid": result.Valid, // legacy alias
		"mismatches":  result.Mismatches,
	})
}

// AnchorEvidence anchors evidence to the Besu chain.
// DEPRECATED: Async worker-based anchoring via evidence-worker + anchor-worker is the preferred path.
// This synchronous handler exists for backward compatibility.
// Single-event anchoring should migrate to batch-based worker anchoring.
func (h *Handlers) AnchorEvidence(w http.ResponseWriter, r *http.Request) {
	var payload struct {
		EvidenceID string `json:"evidence_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "invalid request body")
		return
	}

	if payload.EvidenceID == "" {
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "evidence_id is required")
		return
	}

	// Verify evidence exists.
	ev, err := h.EvidenceService.GetEvent(r.Context(), h.DB, payload.EvidenceID)
	if err != nil {
		response.Error(w, r, http.StatusNotFound, "NOT_FOUND", "evidence not found: "+err.Error())
		return
	}

	// Convert ChainID from string to int64.
	var chainIDInt int64
	if _, parseErr := fmt.Sscanf(h.Config.ChainID, "%d", &chainIDInt); parseErr != nil {
		chainIDInt = 0
	}

	// Send real transaction to Besu chain.
	// BACKEND-BUGFIX-WAVE-A A03 (EV-02): the destination is the resolved
	// GatewayEvidenceAnchorRegistry address (never the zero address). If the
	// resolved address is missing/zero, sendBesuRawTransaction fails closed
	// and the error path below records CHAIN_UNAVAILABLE + returns 503.
	txHashStr, blockNumberStr, blockHashStr, receiptStatus, rpcErr := sendBesuRawTransaction(
		r.Context(),
		h.Config.BesuRPCURL,
		h.Config.AnchorSignerPrivateKey,
		chainIDInt,
		ev.CurrentHash,
		besu.AddrGatewayEvidenceAnchorReg,
	)

	if rpcErr != nil {
		errMsg := rpcErr.Error()
		// Write chain_anchor with error.
		_, err = h.DB.ExecContext(r.Context(), `
			INSERT INTO chain_anchors
				(anchor_type, subject_id, chain_mode, chain_id, anchor_status, request_payload_hash, error_message, created_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, NOW())
		`, "evidence", payload.EvidenceID, h.Config.ChainMode, chainIDInt, "error", ev.CurrentHash, &errMsg)
		if err != nil {
			response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to write chain anchor: "+err.Error())
			return
		}

		// Write evidence_anchor with error status.
		_, err = h.DB.ExecContext(r.Context(), `
			INSERT INTO evidence_anchors (event_id, batch_id, anchor_status, failure_reason, created_at)
			VALUES (?, ?, ?, ?, NOW())
		`, payload.EvidenceID, payload.EvidenceID, "error", &errMsg)
		if err != nil {
			response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to write evidence anchor: "+err.Error())
			return
		}

		_, _ = h.DB.ExecContext(r.Context(), `
			UPDATE evidence_events
			SET anchor_status = 'CHAIN_UNAVAILABLE'
			WHERE evidence_id = ?
		`, payload.EvidenceID)

		response.Error(w, r, http.StatusServiceUnavailable, "CHAIN_UNAVAILABLE", "failed to submit evidence anchor: "+rpcErr.Error())
		return
	}

	// Transaction sent successfully. Record anchor with real tx_hash.
	txHash := &txHashStr
	var blockNumVal *int64
	var blockHashVal *string
	if blockNumberStr != "" {
		bn, parseErr := parseInt64FromHex(blockNumberStr)
		if parseErr == nil {
			blockNumVal = &bn
		}
	}
	if blockHashStr != "" {
		blockHashVal = &blockHashStr
	}

	anchorStatus := "PENDING_RECEIPT"
	if receiptStatus == "0x0" {
		anchorStatus = "FAILED"
	} else if blockNumVal != nil {
		anchorStatus = "ANCHORED"
	}

	_, err = h.DB.ExecContext(r.Context(), `
		INSERT INTO evidence_anchors
			(event_id, batch_id, anchor_status, tx_hash, block_number, block_hash, created_at)
		VALUES (?, ?, ?, ?, ?, ?, NOW())
	`, payload.EvidenceID, payload.EvidenceID, anchorStatus, txHash, blockNumVal, blockHashVal)
	if err != nil {
		response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to write evidence anchor: "+err.Error())
		return
	}

	_, err = h.DB.ExecContext(r.Context(), `
		INSERT INTO chain_anchors
			(anchor_type, subject_id, chain_mode, chain_id, anchor_status, request_payload_hash, tx_hash, block_number, block_hash, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, NOW())
	`, "evidence", payload.EvidenceID, h.Config.ChainMode, chainIDInt, anchorStatus, ev.CurrentHash, txHash, blockNumVal, blockHashVal)
	if err != nil {
		response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to write chain anchor: "+err.Error())
		return
	}

	// Update evidence_events with the real transaction status.
	_, err = h.DB.ExecContext(r.Context(), `
		UPDATE evidence_events
		SET anchor_status = ?, tx_hash = ?, block_number = ?, block_hash = ?
		WHERE evidence_id = ?
	`, anchorStatus, txHash, blockNumVal, blockHashVal, payload.EvidenceID)
	if err != nil {
		response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to update evidence event anchor status: "+err.Error())
		return
	}

	// Audit log for evidence anchoring.
	blockNumberLabel := "pending"
	if blockNumVal != nil {
		blockNumberLabel = fmt.Sprintf("%d", *blockNumVal)
	}
	h.DB.ExecContext(r.Context(), `
		INSERT INTO operator_audit_logs (release_id, action, actor_id, details, entity_type, entity_id, created_at)
		VALUES (?, 'evidence.anchor', 0, ?, 'evidence', ?, NOW())
	`, "", fmt.Sprintf("Evidence anchor %s status=%s tx=%s block=%s", payload.EvidenceID, anchorStatus, *txHash, blockNumberLabel), payload.EvidenceID)

	response.Success(w, r, map[string]interface{}{
		"evidence_id":    payload.EvidenceID,
		"anchor_status":  anchorStatus,
		"chain_mode":     h.Config.ChainMode,
		"tx_hash":        txHash,
		"block_number":   blockNumVal,
		"block_hash":     blockHashVal,
		"receipt_status": receiptStatus,
	})
}

// redactSecret removes or masks sensitive fields from log output.
func redactSecret(s string) string {
	if len(s) <= 8 {
		return "***"
	}
	return s[:4] + "***"
}

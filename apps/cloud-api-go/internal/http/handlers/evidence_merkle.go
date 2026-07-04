package handlers

// evidence_merkle.go — HTTP handlers for the Merkle Tree batch integrity
// verification closed loop (Phase E2).
//
// Routes (registered in router.go Phase E3):
//   POST /evidence/batches/{batchId}/verify-integrity
//   GET  /evidence/batches/{batchId}/events/{evidenceId}/merkle-proof
//   POST /evidence/batches/{batchId}/events/{evidenceId}/verify-proof
//
// These endpoints expose the evidencesvc.VerifyBatchIntegrity / GetMerkleProof /
// VerifyEventProof methods. On-chain root comparison is skipped in this handler
// (OnChainChecked=false) because cloud-api-go does not hold a chain.Client
// instance; callers that need on-chain comparison should wire a ChainBatchViewer
// implementation through VerifyBatchIntegrityWithChain in a separate wiring
// layer. The off-chain closed loop (recompute root + per-event proof verify) is
// fully functional without a chain client.

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"aegisdrive/cloud-api-go/internal/http/response"
)

// VerifyBatchIntegrity verifies a batch's off-chain integrity:
//   - recompute merkle_root (new batches) or batch_root (legacy batches)
//   - verify per-event Merkle proofs (new batches only)
//   - return a full BatchIntegrityReport
//
// On-chain root comparison is skipped (OnChainChecked=false) because this
// handler does not hold a ChainBatchViewer. Use the service-layer
// VerifyBatchIntegrityWithChain method directly to inject one.
func (h *Handlers) VerifyBatchIntegrity(w http.ResponseWriter, r *http.Request) {
	batchID := chi.URLParam(r, "batchId")
	if batchID == "" {
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "batch_id required")
		return
	}
	report, err := h.EvidenceService.VerifyBatchIntegrity(r.Context(), h.DB, batchID)
	if err != nil {
		response.Error(w, r, http.StatusNotFound, "BATCH_NOT_FOUND", err.Error())
		return
	}
	response.Success(w, r, report)
}

// GetMerkleProof returns the stored Merkle proof (leaf_hash + sibling path)
// for a single event in a batch. Legacy batches return an error.
func (h *Handlers) GetMerkleProof(w http.ResponseWriter, r *http.Request) {
	batchID := chi.URLParam(r, "batchId")
	evidenceID := chi.URLParam(r, "evidenceId")
	if batchID == "" || evidenceID == "" {
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "batch_id and evidence_id required")
		return
	}
	proof, err := h.EvidenceService.GetMerkleProof(r.Context(), h.DB, batchID, evidenceID)
	if err != nil {
		response.Error(w, r, http.StatusNotFound, "MERKLE_PROOF_NOT_FOUND", err.Error())
		return
	}
	response.Success(w, r, proof)
}

// VerifyEventProof locally verifies a single event's stored Merkle proof
// against the batch's stored merkle_root. Returns {"verified": bool}.
func (h *Handlers) VerifyEventProof(w http.ResponseWriter, r *http.Request) {
	batchID := chi.URLParam(r, "batchId")
	evidenceID := chi.URLParam(r, "evidenceId")
	if batchID == "" || evidenceID == "" {
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "batch_id and evidence_id required")
		return
	}
	ok, err := h.EvidenceService.VerifyEventProof(r.Context(), h.DB, batchID, evidenceID)
	if err != nil {
		response.Error(w, r, http.StatusNotFound, "MERKLE_PROOF_NOT_FOUND", err.Error())
		return
	}
	response.Success(w, r, map[string]bool{"verified": ok})
}

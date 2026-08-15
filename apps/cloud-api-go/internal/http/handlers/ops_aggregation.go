package handlers

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"aegisdrive/cloud-api-go/internal/application/otacampaignsvc"
	"aegisdrive/cloud-api-go/internal/application/otainstalltaskssvc"
	"aegisdrive/cloud-api-go/internal/application/otaprechecksvc"
	"aegisdrive/cloud-api-go/internal/http/response"
)

// GetHealthMatrix backs GET /api/v1/system/ops/health-matrix.
// Aggregates infrastructure + fleet + evidence + chain + OTA + DK + V2X +
// governance health into a single response.
func (h *Handlers) GetHealthMatrix(w http.ResponseWriter, r *http.Request) {
	if h.HealthMatrixService == nil {
		response.Error(w, r, http.StatusNotImplemented, "NOT_IMPLEMENTED",
			"healthmatrixsvc not configured; backend aggregation unavailable")
		return
	}
	besuRPCURL := ""
	if h.Config != nil {
		besuRPCURL = h.Config.BesuRPCURL
	}
	resp := h.HealthMatrixService.GetHealthMatrix(r.Context(), h.DB, besuRPCURL)
	response.Success(w, r, resp)
}

// PrecheckCampaign backs POST /api/v1/ota/campaigns/precheck.
// Runs readiness checks against each target before a campaign is created.
// If campaign_id is supplied in the request, per-target precheck results are
// also written into ota_install_tasks.precheck_result_json.
func (h *Handlers) PrecheckCampaign(w http.ResponseWriter, r *http.Request) {
	if h.OtaPrecheckService == nil {
		response.Error(w, r, http.StatusNotImplemented, "NOT_IMPLEMENTED",
			"otaprechecksvc not configured; precheck unavailable")
		return
	}
	var req otaprechecksvc.PrecheckRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "invalid request body: "+err.Error())
		return
	}
	if req.ReleaseID == "" {
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "release_id is required")
		return
	}
	resp, err := h.OtaPrecheckService.Precheck(r.Context(), h.DB, req)
	if err != nil {
		response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
		return
	}

	// If campaign_id is supplied, persist precheck results to ota_install_tasks.
	if req.CampaignID != "" && h.OtaInstallTaskSvc != nil && len(resp.Targets) > 0 {
		precheckJSON := make([]otainstalltaskssvc.PrecheckTargetJSON, 0, len(resp.Targets))
		for _, t := range resp.Targets {
			cj := otainstalltaskssvc.PrecheckTargetJSON{
				VehicleID:    t.VehicleID,
				GatewayID:    t.GatewayID,
				Status:       t.Status,
				BlockReasons: t.BlockReasons,
			}
			for _, c := range t.Checks {
				cj.Checks = append(cj.Checks, otainstalltaskssvc.CheckJSON{
					Name: c.Name, Status: c.Status, Reason: c.Reason,
				})
			}
			precheckJSON = append(precheckJSON, cj)
		}
		_ = h.OtaInstallTaskSvc.UpdatePrecheckResult(r.Context(), h.DB, req.CampaignID, precheckJSON)
	}

	response.Success(w, r, resp)
}

// GetCampaignOpsDetail backs GET /api/v1/ota/campaigns/{campaignId}/ops-detail.
//
// Aggregates campaign + release + tasks + evidence + failures + timeline.
// Replaces the previous 501 stub. If ota_install_tasks table is missing the
// response still returns (with empty tasks/evidence), rather than 501, so the
// frontend can render what it has.
func (h *Handlers) GetCampaignOpsDetail(w http.ResponseWriter, r *http.Request) {
	if h.OtaInstallTaskSvc == nil {
		response.Error(w, r, http.StatusNotImplemented, "NOT_IMPLEMENTED",
			"otainstalltaskssvc not configured; ops-detail unavailable")
		return
	}
	campaignID := chi.URLParam(r, "campaignId")
	resp, err := h.OtaInstallTaskSvc.GetOpsDetail(r.Context(), h.DB, campaignID)
	if err != nil {
		if errors.Is(err, otainstalltaskssvc.ErrCampaignNotFound) {
			response.Error(w, r, http.StatusNotFound, "NOT_FOUND", "campaign not found")
			return
		}
		response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
		return
	}
	response.Success(w, r, resp)
}

// ListCampaignTasks backs GET /api/v1/ota/campaigns/{campaignId}/tasks.
//
// Returns paged install tasks for a campaign, with status filter and summary.
// ANCHORED honesty: anchor_status='ANCHORED' with empty tx_hash or
// block_number <= 0 is downgraded to PENDING_RECEIPT in the response.
func (h *Handlers) ListCampaignTasks(w http.ResponseWriter, r *http.Request) {
	if h.OtaInstallTaskSvc == nil {
		response.Error(w, r, http.StatusNotImplemented, "NOT_IMPLEMENTED",
			"otainstalltaskssvc not configured; tasks listing unavailable")
		return
	}
	q := r.URL.Query()
	campaignID := chi.URLParam(r, "campaignId")
	limit := 50
	if l := q.Get("limit"); l != "" {
		if v, err := strconv.Atoi(l); err == nil && v > 0 && v <= 500 {
			limit = v
		}
	}
	offset := 0
	if o := q.Get("offset"); o != "" {
		if v, err := strconv.Atoi(o); err == nil && v >= 0 {
			offset = v
		}
	}
	resp, err := h.OtaInstallTaskSvc.ListTasks(r.Context(), h.DB, otainstalltaskssvc.ListTasksQuery{
		CampaignID: campaignID,
		Status:     q.Get("status"),
		Phase:      q.Get("phase"),
		VehicleID:  q.Get("vehicle_id"),
		GatewayID:  q.Get("gateway_id"),
		Limit:      limit,
		Offset:     offset,
	})
	if err != nil {
		if errors.Is(err, otainstalltaskssvc.ErrTableMissing) {
			response.Error(w, r, http.StatusNotImplemented, "NOT_IMPLEMENTED",
				"ota_install_tasks table is BACKEND_REQUIRED; run migration up46")
			return
		}
		response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
		return
	}
	response.Success(w, r, resp)
}

// PostCampaignAction backs POST /api/v1/ota/campaigns/{campaignId}/actions.
//
// Executes START / PAUSE / RESUME / RETRY_FAILED / REVOKE / CLOSE.
// REVOKE requires a non-empty reason. RETRY_FAILED only acts on INSTALL_FAILED
// tasks. CLOSE requires all tasks to be in a terminal state. All actions write
// operator audit logs.
func (h *Handlers) PostCampaignAction(w http.ResponseWriter, r *http.Request) {
	if h.OtaInstallTaskSvc == nil {
		response.Error(w, r, http.StatusNotImplemented, "NOT_IMPLEMENTED",
			"otainstalltaskssvc not configured; campaign actions unavailable")
		return
	}
	campaignID := chi.URLParam(r, "campaignId")
	var req otainstalltaskssvc.ActionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "invalid request body: "+err.Error())
		return
	}
	resp, err := h.OtaInstallTaskSvc.ApplyAction(r.Context(), h.DB, campaignID, req)
	if err != nil {
		switch {
		case errors.Is(err, otainstalltaskssvc.ErrValidation):
			response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		case errors.Is(err, otainstalltaskssvc.ErrConflict):
			response.Error(w, r, http.StatusConflict, "CONFLICT", err.Error())
		case errors.Is(err, otainstalltaskssvc.ErrCampaignNotFound):
			response.Error(w, r, http.StatusNotFound, "NOT_FOUND", err.Error())
		case errors.Is(err, otainstalltaskssvc.ErrTableMissing):
			response.Error(w, r, http.StatusNotImplemented, "NOT_IMPLEMENTED", err.Error())
		case func() bool { var te *otacampaignsvc.TransitionError; return errors.As(err, &te) }():
			// F-006: canonical state-machine violations are 409 CAMPAIGN_STATE,
			// never a 500 (e.g. START on a campaign in a non-startable state).
			response.Error(w, r, http.StatusConflict, "CAMPAIGN_STATE", err.Error())
		default:
			response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
		}
		return
	}
	response.Success(w, r, resp)
}

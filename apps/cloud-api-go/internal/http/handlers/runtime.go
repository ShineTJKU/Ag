package handlers

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"aegisdrive/cloud-api-go/internal/http/response"
)

// MatrixServiceStatus represents the health status of a single runtime service.
type MatrixServiceStatus struct {
	Name          string                 `json:"name"`
	Kind          string                 `json:"kind"`
	Critical      bool                   `json:"critical"`
	Status        string                 `json:"status"` // PASS, FAIL, DEGRADED, NOT_STARTED, NOT_CONFIGURED, STALE
	LatencyMS     int64                  `json:"latency_ms"`
	Error         string                 `json:"error,omitempty"`
	LastCheckedAt string                 `json:"last_checked_at"`
	Stale         bool                   `json:"stale"`
	Source        string                 `json:"source"` // "live", "snapshot", "circuit_open"
	HTTPStatus    int                    `json:"http_status,omitempty"`
	Details       map[string]interface{} `json:"details,omitempty"`
}

// MatrixSnapshot is the cached result of a full matrix scan.
type MatrixSnapshot struct {
	Status      string                 `json:"status"`
	GeneratedAt string                 `json:"generated_at"`
	Services    []MatrixServiceStatus  `json:"services"`
}

// circuitState tracks failure counts for a single service.
type circuitState struct {
	mu            sync.Mutex
	consecFails   int
	lastFailAt    time.Time
	cooldownUntil time.Time
}

const (
	circuitThreshold  = 3                // consecutive failures to open circuit
	circuitCooldown   = 20 * time.Second
	bgRefreshInterval = 5 * time.Second
	firstRefreshMax   = 1000 * time.Millisecond

	// Tiered timeouts
	coreTimeout        = 1500 * time.Millisecond
	semiRuntimeTimeout = 1000 * time.Millisecond
	optionalTimeout    = 500 * time.Millisecond
)

var (
	// Snapshot state
	snapshotMu sync.RWMutex
	snapshot   *MatrixSnapshot
	bgOnce     sync.Once
	bgStopCh   chan struct{}

	// Circuit breakers per service kind
	circuitsMu sync.Mutex
	circuits   = map[string]*circuitState{}

	v2xMu        sync.Mutex
	v2xClearedAt *time.Time

	// ---- Keep old matrixCache for backward compat (will be phased out) ----
	matrixCacheMu  sync.Mutex
	matrixCached   []MatrixServiceStatus
	matrixCachedAt time.Time
)

type probeDef struct {
	Name     string
	Kind     string
	URL      string
	Critical bool
	Timeout  time.Duration
	Tier     string // "core", "semiruntime", "optional"
}

func probeDefs(h *Handlers) []probeDef {
	gwURL := getenvAny("GATEWAY_URL", "AEGIS_GATEWAY_URL", "http://gateway-cpp:8200") + "/health"
	shURL := getenvAny("SIGNAL_HUB_URL", "AEGIS_SIGNAL_HUB_URL", "http://signal-hub:8300") + "/health"
	vtURL := getenvAny("VEHICLE_TWIN_URL", "AEGIS_VEHICLE_TWIN_URL", "http://vehicle-digital-twin:8400") + "/health"
	cwURL := getenvAny("CONSOLE_WEB_URL", "AEGIS_CONSOLE_WEB_URL", "")

	return []probeDef{
		{"Cloud API", "cloud_api", "", true, coreTimeout, "core"},
		{"MySQL", "database", "", true, coreTimeout, "core"},
		{"MinIO", "storage", "", true, coreTimeout, "core"},
		{"Besu", "besu", h.Config.BesuRPCURL, true, coreTimeout, "core"},
		{"Gateway", "gateway", gwURL, true, semiRuntimeTimeout, "semiruntime"},
		{"Simulator", "vehicle_simulator", getenvAny("SIMULATOR_URL", "AEGIS_SIMULATOR_URL", "http://vehicle-simulator:8400") + "/health", true, semiRuntimeTimeout, "semiruntime"},
		{"Signal Hub", "signal_hub", shURL, false, optionalTimeout, "optional"},
		{"Vehicle Twin", "vehicle_twin", vtURL, false, optionalTimeout, "optional"},
		{"Console Web", "console_web", cwURL, false, optionalTimeout, "optional"},
	}
}

// ---------------------------------------------------------------------------
// Circuit breaker helpers
// ---------------------------------------------------------------------------

func getCircuit(kind string) *circuitState {
	circuitsMu.Lock()
	defer circuitsMu.Unlock()
	if c, ok := circuits[kind]; ok {
		return c
	}
	c := &circuitState{}
	circuits[kind] = c
	return c
}

func (c *circuitState) allow() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.cooldownUntil.IsZero() {
		return true
	}
	if time.Now().After(c.cooldownUntil) {
		c.cooldownUntil = time.Time{}
		c.consecFails = 0
		return true
	}
	return false
}

func (c *circuitState) recordSuccess() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.consecFails = 0
	c.cooldownUntil = time.Time{}
}

func (c *circuitState) recordFailure() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.consecFails++
	c.lastFailAt = time.Now()
	if c.consecFails >= circuitThreshold {
		c.cooldownUntil = time.Now().Add(circuitCooldown)
	}
}

// ---------------------------------------------------------------------------
// Background refresh goroutine
// ---------------------------------------------------------------------------

func (h *Handlers) startBgRefresh() {
	bgOnce.Do(func() {
		bgStopCh = make(chan struct{})
		go h.bgRefreshLoop()
	})
}

func (h *Handlers) bgRefreshLoop() {
	ticker := time.NewTicker(bgRefreshInterval)
	defer ticker.Stop()

	// Do initial refresh immediately
	h.doFullRefresh()

	for {
		select {
		case <-bgStopCh:
			return
		case <-ticker.C:
			h.doFullRefresh()
		}
	}
}

// StopBgRefresh stops the background refresh goroutine (for clean shutdown).
func StopBgRefresh() {
	if bgStopCh != nil {
		close(bgStopCh)
	}
}

// ---------------------------------------------------------------------------
// RuntimeMatrix — always return snapshot, never block
// ---------------------------------------------------------------------------

func (h *Handlers) RuntimeMatrix(w http.ResponseWriter, r *http.Request) {
	// Start background refresh if not already running
	h.startBgRefresh()

	// Read snapshot (fast path)
	snapshotMu.RLock()
	snap := snapshot
	snapshotMu.RUnlock()

	if snap == nil {
		// First call — no snapshot yet. Do a bounded synchronous refresh.
		snap = h.doBoundedFirstRefresh()
	}

	// Compute cache_age_ms
	cacheAgeMS := int64(0)
	if snap != nil {
		if t, err := time.Parse(time.RFC3339, snap.GeneratedAt); err == nil {
			cacheAgeMS = time.Since(t).Milliseconds()
		}
	}

	response.Success(w, r, map[string]interface{}{
		"status":       snap.Status,
		"profile":      h.Config.ChainMode,
		"generated_at": snap.GeneratedAt,
		"cache_age_ms": cacheAgeMS,
		"services":     snap.Services,
		"reports_dir":  h.Config.ReportsDir,
	})
}

// doBoundedFirstRefresh runs a single refresh with a hard timeout of firstRefreshMax.
func (h *Handlers) doBoundedFirstRefresh() *MatrixSnapshot {
	ctx, cancel := context.WithTimeout(context.Background(), firstRefreshMax)
	defer cancel()

	h.doFullRefreshWithContext(ctx)

	snapshotMu.RLock()
	snap := snapshot
	snapshotMu.RUnlock()
	if snap != nil {
		return snap
	}

	// If still nil (all probes timed out), return a minimal degraded snapshot
	now := time.Now().UTC().Format(time.RFC3339)
	return &MatrixSnapshot{
		Status:      "DEGRADED",
		GeneratedAt: now,
		Services:    []MatrixServiceStatus{},
	}
}

// ---------------------------------------------------------------------------
// Full refresh (used by both background and bounded first refresh)
// ---------------------------------------------------------------------------

func (h *Handlers) doFullRefresh() {
	h.doFullRefreshWithContext(context.Background())
}

func (h *Handlers) doFullRefreshWithContext(parentCtx context.Context) {
	defs := probeDefs(h)
	results := make([]MatrixServiceStatus, len(defs))
	var wg sync.WaitGroup

	for i, def := range defs {
		// Check circuit breaker
		c := getCircuit(def.Kind)
		if !c.allow() {
			// Circuit open — return stale status
			results[i] = MatrixServiceStatus{
				Name:          def.Name,
				Kind:          def.Kind,
				Critical:      def.Critical,
				Status:        "DEGRADED",
				LatencyMS:     0,
				Error:         "circuit open: too many consecutive failures",
				LastCheckedAt: time.Now().UTC().Format(time.RFC3339),
				Stale:         true,
				Source:        "circuit_open",
			}
			continue
		}

		// Optional service with empty URL → NOT_CONFIGURED
		if def.Tier == "optional" && strings.TrimSpace(def.URL) == "" {
			results[i] = MatrixServiceStatus{
				Name:          def.Name,
				Kind:          def.Kind,
				Critical:      def.Critical,
				Status:        "NOT_CONFIGURED",
				LatencyMS:     0,
				Error:         "optional service not configured",
				LastCheckedAt: time.Now().UTC().Format(time.RFC3339),
				Stale:         false,
				Source:        "live",
			}
			continue
		}

		wg.Add(1)
		go func(idx int, d probeDef) {
			defer wg.Done()

			probeCtx, cancel := context.WithTimeout(parentCtx, d.Timeout)
			defer cancel()

			var result MatrixServiceStatus
			switch d.Kind {
			case "cloud_api":
				result = h.probeCloudAPINew(probeCtx, d)
			case "database":
				result = h.probeDatabaseNew(probeCtx, d)
			case "storage":
				result = h.probeStorageNew(probeCtx, d)
			case "besu":
				result = h.probeBesuNew(probeCtx, d)
			case "gateway", "signal_hub", "vehicle_twin", "vehicle_simulator":
				result = probeHTTPNew(probeCtx, d)
			case "console_web":
				result = probeOptionalHTTPNew(probeCtx, d)
			}

			// If context timed out, mark appropriately
			if probeCtx.Err() != nil {
				result.Status = "DEGRADED"
				result.Error = "timeout after " + d.Timeout.String()
				result.Stale = true
			}

			// Record circuit breaker state
			cb := getCircuit(d.Kind)
			if result.Status == "FAIL" || result.Status == "DEGRADED" {
				cb.recordFailure()
			} else {
				cb.recordSuccess()
			}

			results[idx] = result
		}(i, def)
	}

	wg.Wait()

	// Compute overall status
	overall := computeMatrixStatus(results)

	// Store snapshot
	snap := &MatrixSnapshot{
		Status:      overall,
		GeneratedAt: time.Now().UTC().Format(time.RFC3339),
		Services:    results,
	}

	snapshotMu.Lock()
	snapshot = snap
	snapshotMu.Unlock()
}

// computeMatrixStatus derives the overall matrix status from service results.
func computeMatrixStatus(services []MatrixServiceStatus) string {
	coreAllPass := true
	anyCoreFail := false

	for _, svc := range services {
		if svc.Critical {
			switch svc.Status {
			case "FAIL":
				anyCoreFail = true
				coreAllPass = false
			case "DEGRADED", "NOT_STARTED", "STALE":
				coreAllPass = false
			}
		}
	}

	if anyCoreFail {
		return "FAIL"
	}
	if !coreAllPass {
		return "DEGRADED"
	}
	// All critical services pass
	// Check runtime services
	for _, svc := range services {
		if !svc.Critical {
			if svc.Status == "FAIL" || svc.Status == "DEGRADED" {
				return "CORE_PASS_RUNTIME_DEGRADED"
			}
			if svc.Status == "NOT_CONFIGURED" || svc.Status == "NOT_STARTED" {
				return "CORE_PASS_RUNTIME_DEGRADED" // optional not started shouldn't cause API_FAILED
			}
		}
	}
	return "PASS"
}

// ---------------------------------------------------------------------------
// Probe implementations (with timeout from probeDef)
// ---------------------------------------------------------------------------

func (h *Handlers) probeCloudAPINew(ctx context.Context, d probeDef) MatrixServiceStatus {
	return MatrixServiceStatus{
		Name:          d.Name,
		Kind:          d.Kind,
		Critical:      d.Critical,
		Status:        "PASS",
		LatencyMS:     0,
		LastCheckedAt: time.Now().UTC().Format(time.RFC3339),
		Stale:         false,
		Source:        "live",
		Details: map[string]interface{}{
			"service_name": "AegisDrive Go Cloud API",
		},
	}
}

func (h *Handlers) probeDatabaseNew(ctx context.Context, d probeDef) MatrixServiceStatus {
	start := time.Now()
	err := h.DB.PingContext(ctx)
	lat := time.Since(start).Milliseconds()
	result := MatrixServiceStatus{
		Name:          d.Name,
		Kind:          d.Kind,
		Critical:      d.Critical,
		LatencyMS:     lat,
		LastCheckedAt: time.Now().UTC().Format(time.RFC3339),
		Stale:         false,
		Source:        "live",
	}
	if err != nil {
		result.Status = "FAIL"
		result.Error = err.Error()
		return result
	}
	result.Status = "PASS"
	result.Details = map[string]interface{}{"driver": "mysql"}
	return result
}

func (h *Handlers) probeStorageNew(ctx context.Context, d probeDef) MatrixServiceStatus {
	start := time.Now()
	result := MatrixServiceStatus{
		Name:          d.Name,
		Kind:          d.Kind,
		Critical:      d.Critical,
		LatencyMS:     time.Since(start).Milliseconds(),
		LastCheckedAt: time.Now().UTC().Format(time.RFC3339),
		Stale:         false,
		Source:        "live",
	}
	if h.Storage == nil {
		result.Status = "SKIPPED"
		result.Error = "storage client not configured"
		return result
	}
	ok, err := h.Storage.BucketExists(ctx)
	result.LatencyMS = time.Since(start).Milliseconds()
	if err != nil {
		result.Status = "FAIL"
		result.Error = err.Error()
		return result
	}
	if !ok {
		result.Status = "FAIL"
		result.Error = "bucket does not exist"
		return result
	}
	result.Status = "PASS"
	result.Details = map[string]interface{}{"bucket": h.Config.MinIOBucket}
	return result
}

func (h *Handlers) probeBesuNew(ctx context.Context, d probeDef) MatrixServiceStatus {
	start := time.Now()
	result := MatrixServiceStatus{
		Name:          d.Name,
		Kind:          d.Kind,
		Critical:      d.Critical,
		LastCheckedAt: time.Now().UTC().Format(time.RFC3339),
		Stale:         false,
		Source:        "live",
	}
	if strings.TrimSpace(h.Config.BesuRPCURL) == "" {
		result.Status = "NOT_CONFIGURED"
		result.Error = "Besu RPC URL not configured"
		return result
	}
	blockNumber, chainID, err := callBesuRPC(ctx, h.Config.BesuRPCURL)
	result.LatencyMS = time.Since(start).Milliseconds()
	if err != nil {
		result.Status = "FAIL"
		result.Error = err.Error()
		return result
	}
	result.Status = "PASS"
	result.Details = map[string]interface{}{"block_number": blockNumber, "chain_id": chainID}
	return result
}

func probeHTTPNew(ctx context.Context, d probeDef) MatrixServiceStatus {
	start := time.Now()
	result := MatrixServiceStatus{
		Name:          d.Name,
		Kind:          d.Kind,
		Critical:      d.Critical,
		LastCheckedAt: time.Now().UTC().Format(time.RFC3339),
		Stale:         false,
		Source:        "live",
	}

	if strings.TrimSpace(d.URL) == "" {
		result.Status = "NOT_CONFIGURED"
		result.Error = "URL not configured"
		return result
	}

	client := &http.Client{Timeout: d.Timeout}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, d.URL, nil)
	if err != nil {
		result.Status = "FAIL"
		result.Error = err.Error()
		return result
	}
	resp, err := client.Do(req)
	result.LatencyMS = time.Since(start).Milliseconds()
	if err != nil {
		// Classify error type
		errStr := err.Error()
		result.Status = "NOT_STARTED"
		if strings.Contains(strings.ToLower(errStr), "connection refused") {
			result.Error = "connection refused"
		} else if strings.Contains(strings.ToLower(errStr), "timeout") {
			result.Error = "connection timeout"
		} else if strings.Contains(strings.ToLower(errStr), "no such host") {
			result.Error = "host not found"
		} else {
			result.Error = errStr
		}
		return result
	}
	defer resp.Body.Close()
	result.HTTPStatus = resp.StatusCode
	if resp.StatusCode >= 200 && resp.StatusCode < 400 {
		result.Status = "PASS"
		return result
	}
	result.Status = "DEGRADED"
	result.Error = fmt.Sprintf("HTTP %d", resp.StatusCode)
	return result
}

func probeOptionalHTTPNew(ctx context.Context, d probeDef) MatrixServiceStatus {
	if strings.TrimSpace(d.URL) == "" {
		return MatrixServiceStatus{
			Name:          d.Name,
			Kind:          d.Kind,
			Critical:      d.Critical,
			Status:        "NOT_CONFIGURED",
			LatencyMS:     0,
			Error:         "optional service not configured",
			LastCheckedAt: time.Now().UTC().Format(time.RFC3339),
			Stale:         false,
			Source:        "live",
		}
	}
	// console_web might not be running — if connection refused, mark NOT_STARTED
	start := time.Now()
	result := MatrixServiceStatus{
		Name:          d.Name,
		Kind:          d.Kind,
		Critical:      d.Critical,
		LastCheckedAt: time.Now().UTC().Format(time.RFC3339),
		Stale:         false,
		Source:        "live",
	}

	client := &http.Client{Timeout: d.Timeout}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, d.URL, nil)
	if err != nil {
		result.Status = "NOT_CONFIGURED"
		result.Error = "URL invalid: " + err.Error()
		return result
	}
	resp, err := client.Do(req)
	result.LatencyMS = time.Since(start).Milliseconds()
	if err != nil {
		result.Status = "NOT_STARTED"
		result.Error = "not reachable: " + err.Error()
		return result
	}
	defer resp.Body.Close()
	result.HTTPStatus = resp.StatusCode
	if resp.StatusCode >= 200 && resp.StatusCode < 400 {
		result.Status = "PASS"
		return result
	}
	result.Status = "NOT_STARTED"
	result.Error = fmt.Sprintf("HTTP %d", resp.StatusCode)
	return result
}

// ---------------------------------------------------------------------------
// V2X Candidates (UNCHANGED from original)
// ---------------------------------------------------------------------------

func (h *Handlers) GetV2XCandidates(w http.ResponseWriter, r *http.Request) {
	type candidate struct {
		CandidateID  string   `json:"candidate_id"`
		EventType    string   `json:"event_type"`
		SupportCount int      `json:"support_count"`
		NodeCount    int      `json:"node_count"`
		Threshold    int      `json:"threshold"`
		Status       string   `json:"status"`
		Sources      []string `json:"sources"`
		LastSeenAt   string   `json:"last_seen_at,omitempty"`
	}

	threshold := 3
	nodeCount := countRows(r.Context(), h.DB, `SELECT COUNT(*) FROM gateways`)
	if nodeCount < threshold {
		nodeCount = threshold
	}

	rows, err := h.DB.QueryContext(r.Context(), `
		SELECT evidence_id, event_type, data, payload_json, created_at
		FROM evidence_events
		WHERE LOWER(event_type) LIKE '%v2x%' OR LOWER(event_type) LIKE '%hazard%'
		ORDER BY created_at DESC LIMIT 50
	`)
	if err != nil {
		response.Error(w, r, http.StatusInternalServerError, "V2X_QUERY_FAILED", "failed to query V2X evidence candidates: "+err.Error())
		return
	}
	defer rows.Close()

	var items []candidate
	for rows.Next() {
		var id, eventType string
		var dataRaw, payloadRaw sql.NullString
		var createdAt time.Time
		if err := rows.Scan(&id, &eventType, &dataRaw, &payloadRaw, &createdAt); err != nil {
			response.Error(w, r, http.StatusInternalServerError, "V2X_SCAN_FAILED", "failed to scan V2X candidate: "+err.Error())
			return
		}
		payloadText := dataRaw.String
		if payloadText == "" {
			payloadText = payloadRaw.String
		}
		var payload map[string]interface{}
		if payloadText == "" || json.Unmarshal([]byte(payloadText), &payload) != nil {
			continue
		}
		candidateState, _ := payload["candidate_state"].(map[string]interface{})
		if candidateState == nil {
			candidateState = payload
		}
		supportCount, supportOK := numberAsInt(candidateState["support_count"])
		thresholdValue, thresholdOK := numberAsInt(candidateState["threshold"])
		if !supportOK || !thresholdOK {
			continue
		}
		nodeCountValue, ok := numberAsInt(candidateState["node_count"])
		if !ok {
			nodeCountValue = nodeCount
		}
		statusValue, _ := candidateState["status"].(string)
		if statusValue == "" {
			if supportCount >= thresholdValue {
				statusValue = "CONFIRMED"
			} else {
				statusValue = "CANDIDATE"
			}
		}
		sources := []string{"gateway_evidence"}
		if rawSources, ok := candidateState["supporters"].([]interface{}); ok {
			sources = make([]string, 0, len(rawSources))
			for _, item := range rawSources {
				if source, ok := item.(string); ok {
					sources = append(sources, source)
				}
			}
		}
		items = append(items, candidate{
			CandidateID:  id,
			EventType:    eventType,
			SupportCount: supportCount,
			NodeCount:    nodeCountValue,
			Threshold:    thresholdValue,
			Status:       statusValue,
			Sources:      sources,
			LastSeenAt:   createdAt.UTC().Format(time.RFC3339),
		})
	}

	v2xMu.Lock()
	clearedAt := v2xClearedAt
	v2xMu.Unlock()
	if clearedAt != nil {
		filtered := make([]candidate, 0, len(items))
		for _, item := range items {
			if item.LastSeenAt == "" {
				continue
			}
			if t, err := time.Parse(time.RFC3339, item.LastSeenAt); err == nil && t.After(*clearedAt) {
				filtered = append(filtered, item)
			}
		}
		items = filtered
	}

	status := "EMPTY"
	if len(items) > 0 {
		status = "PARTIAL"
	}
	supportTotal := 0
	for _, item := range items {
		supportTotal += item.SupportCount
	}
	response.Success(w, r, map[string]interface{}{
		"status":        status,
		"candidates":    items,
		"support_count": supportTotal,
		"node_count":    nodeCount,
		"threshold":     threshold,
		"cleared_at":    clearedAt,
	})
}

func numberAsInt(value interface{}) (int, bool) {
	switch v := value.(type) {
	case int:
		return v, true
	case int64:
		return int(v), true
	case float64:
		return int(v), true
	case json.Number:
		i, err := v.Int64()
		return int(i), err == nil
	default:
		return 0, false
	}
}

func (h *Handlers) ClearV2XCandidates(w http.ResponseWriter, r *http.Request) {
	now := time.Now().UTC()
	v2xMu.Lock()
	v2xClearedAt = &now
	v2xMu.Unlock()
	_, _ = h.DB.ExecContext(r.Context(), `
		INSERT INTO operator_audit_logs
			(action, status, target_type, target_id, request_path, created_at)
		VALUES ('v2x.candidates.clear', 'success', 'v2x', 'candidate_pool', '/api/v1/v2x/candidates/clear', NOW())
	`)
	response.Success(w, r, map[string]interface{}{
		"status":     "CLEARED",
		"cleared_at": now.Format(time.RFC3339),
	})
}

func (h *Handlers) DigitalKeyStatus(w http.ResponseWriter, r *http.Request) {
	// PRE-CPDL-DKSTATUS-10: the DK status aggregate reads the REAL DK
	// authority tables (digital_key_grants / digital_key_authorizations /
	// offline_dk_leases) — NEVER the parasitic ota_key_grants (OTA rows are
	// OTA truth, not DK truth).
	grants, err := queryMaps(r.Context(), h.DB, `
		SELECT grant_id, request_id, vehicle_id, gateway_id, status, valid_from, valid_until,
		       revoked_at, revoke_reason, evidence_id, anchor_status
		FROM digital_key_grants ORDER BY created_at DESC LIMIT 100
	`)
	if err != nil {
		response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to query digital_key_grants: "+err.Error())
		return
	}
	bindings, err := queryMaps(r.Context(), h.DB, `
		SELECT id, vehicle_id, gateway_id, bound_at
		FROM vehicle_gateway_bindings ORDER BY bound_at DESC LIMIT 100
	`)
	if err != nil {
		response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to query vehicle_gateway_bindings: "+err.Error())
		return
	}
	revocations, err := queryMaps(r.Context(), h.DB, `
		SELECT action, target_type, target_id, reason, created_at
		FROM operator_audit_logs
		WHERE LOWER(action) LIKE '%revok%' OR LOWER(action) LIKE '%authorization%'
		ORDER BY created_at DESC LIMIT 100
	`)
	if err != nil {
		response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to query operator_audit_logs: "+err.Error())
		return
	}
	// Offline DK lease truth joins the aggregate (issued leases are DK
	// capability, not OTA grants). BACKEND-BUGFIX-WAVE-A A01: column names
	// match the up90 schema (validity_start/validity_end, created_at/
	// updated_at) — offline_dk_leases has no valid_from/valid_until/
	// issued_at/reconciled_at columns.
	leases, err := queryMaps(r.Context(), h.DB, `
		SELECT lease_id, vehicle_id, gateway_id, status, validity_start, validity_end, created_at, updated_at
		FROM offline_dk_leases ORDER BY created_at DESC LIMIT 100
	`)
	if err != nil {
		response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to query offline_dk_leases: "+err.Error())
		return
	}

	// BACKEND-BUGFIX-WAVE-A A01 (DK-F11): summary counts must match DB truth.
	// authorized = ACTIVE grants not revoked and not yet expired; revoked =
	// status REVOKED or revoked_at set; expired = status EXPIRED or an ACTIVE
	// grant past valid_until. Each grant falls into exactly one bucket.
	authorized := 0
	expired := 0
	revoked := 0
	for _, grant := range grants {
		grantStatus, _ := grant["status"].(string)
		if grantStatus == "REVOKED" {
			revoked++
			continue
		}
		if v, ok := grant["revoked_at"].(time.Time); ok && !v.IsZero() {
			revoked++
			continue
		}
		if grantStatus == "EXPIRED" {
			expired++
			continue
		}
		if expires, ok := grant["valid_until"].(time.Time); ok && !expires.IsZero() && time.Now().After(expires) {
			expired++
			continue
		}
		authorized++
	}

	status := "EMPTY"
	if len(grants) > 0 || len(bindings) > 0 || len(revocations) > 0 || len(leases) > 0 {
		status = "PARTIAL"
	}
	response.Success(w, r, map[string]interface{}{
		"status":      status,
		"grants":      grants,
		"bindings":    bindings,
		"leases":      leases,
		"revocations": revocations,
		"summary": map[string]interface{}{
			"authorized": authorized,
			"revoked":    revoked,
			"expired":    expired,
			"bindings":   len(bindings),
		},
	})
}

func (h *Handlers) DeploymentStatus(w http.ResponseWriter, r *http.Request) {
	checks := []map[string]interface{}{
		fileCheck("docker_compose_qbft_final", "infra/docker/docker-compose.qbft-final.yml"),
		fileCheck("docker_compose_platform_qbft", "infra/docker/docker-compose.platform-qbft.yml"),
		fileCheck("k8s_kustomization", "infra/k8s/kustomization.yaml"),
		fileCheck("k8s_check_ps1", "scripts/k8s-check.ps1"),
		fileCheck("frontend_completion_report", "reports/audit/frontend_function_completion.md"),
		fileCheck("backend_runtime_report", "reports/audit/backend_runtime_acceptance.md"),
		fileCheck("three_scene_report", "reports/audit/three_scene_protection_audit.md"),
		fileCheck("runtime_matrix_report", "reports/audit/full_function_runtime_matrix.md"),
	}

	status := "PASS"
	for _, check := range checks {
		if check["status"] != "PASS" {
			status = "PARTIAL"
			break
		}
	}
	response.Success(w, r, map[string]interface{}{
		"status":      status,
		"checks":      checks,
		"reports_dir": h.Config.ReportsDir,
	})
}

// ---------------------------------------------------------------------------
// Utility functions (UNCHANGED from original)
// ---------------------------------------------------------------------------

func getenvAny(keys ...string) string {
	fallback := ""
	if len(keys) > 0 {
		fallback = keys[len(keys)-1]
	}
	for _, key := range keys[:len(keys)-1] {
		if v := os.Getenv(key); v != "" {
			return strings.TrimRight(v, "/")
		}
	}
	return strings.TrimRight(fallback, "/")
}

func countRows(ctx context.Context, db *sql.DB, query string) int {
	var n int
	if err := db.QueryRowContext(ctx, query).Scan(&n); err != nil {
		return 0
	}
	return n
}

// queryMaps executes a SELECT and returns the rows as maps keyed by column
// name. BACKEND-BUGFIX-WAVE-A A01: errors are returned to the caller instead
// of being swallowed into an empty result — a broken query must surface as a
// 5xx, never as a silent 200 with missing data.
func queryMaps(ctx context.Context, db *sql.DB, query string) ([]map[string]interface{}, error) {
	rows, err := db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("query failed: %w", err)
	}
	defer rows.Close()

	cols, err := rows.Columns()
	if err != nil {
		return nil, fmt.Errorf("read columns: %w", err)
	}
	out := []map[string]interface{}{}
	for rows.Next() {
		values := make([]interface{}, len(cols))
		ptrs := make([]interface{}, len(cols))
		for i := range values {
			ptrs[i] = &values[i]
		}
		if err := rows.Scan(ptrs...); err != nil {
			return nil, fmt.Errorf("scan row: %w", err)
		}
		row := map[string]interface{}{}
		for i, col := range cols {
			v := values[i]
			if b, ok := v.([]byte); ok {
				row[col] = string(b)
			} else {
				row[col] = v
			}
		}
		out = append(out, row)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate rows: %w", err)
	}
	return out, nil
}

func fileCheck(name, path string) map[string]interface{} {
	info, err := os.Stat(path)
	if err != nil {
		return map[string]interface{}{
			"name":   name,
			"path":   filepath.ToSlash(path),
			"status": "SKIPPED",
			"error":  err.Error(),
		}
	}
	return map[string]interface{}{
		"name":        name,
		"path":        filepath.ToSlash(path),
		"status":      "PASS",
		"size_bytes":  info.Size(),
		"modified_at": info.ModTime().UTC().Format(time.RFC3339),
	}
}

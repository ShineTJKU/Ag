package projectioningest

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"aegisdrive/cloud-workers-go/internal/projection"
)

// QueryServer is the production external query entry for the projection read
// model. It exposes ReadDerivedState over HTTP so a business service can
// query the derived per-subject projection state (the same read the previously
// in-memory stores provided, now in MySQL). It is READ-ONLY: it never writes
// to the projection; reads come straight from the derived state table and are
// authoritative only to the extent the projector has folded accepted final
// events.
//
// This is the "对外入口（cloud-api 端点或 gRPC）" the audit FIND-1 required:
// a production caller of ReadDerivedState. It lives in the workers module that
// OWNS the projection package (internal visibility) and is intentionally
// decoupled from cloud-api-go to avoid a cross-module dependency on the code
// that owns the read model.
type QueryServer struct {
	proj   Projector
	logger *log.Logger
	addr   string
}

// NewQueryServer builds the query server over the projector.
func NewQueryServer(proj Projector, addr string, logger *log.Logger) *QueryServer {
	if logger == nil {
		logger = log.Default()
	}
	return &QueryServer{proj: proj, logger: logger, addr: addr}
}

// Handler returns the HTTP handler exposing the projection query routes.
//
//	GET /projection/state?domain=<d>&subject=<s>
//
// Returns 200 with {"state": {...}} when the subject has derived state, 200
// with {"state": null} when it does not exist yet (nil, nil from
// ReadDerivedState), and 400 for missing/malformed params. Domain must be one
// of the canonical projection domains (foundation/legitimacy/digitalkey/ota/
// v2x/evidence/transition).
func (s *QueryServer) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/projection/state", s.handleState)
	return mux
}

// Run starts the HTTP listener and blocks until ctx is cancelled (or a fatal
// serve error). It is the production query daemon entry.
func (s *QueryServer) Run(ctx context.Context) error {
	srv := &http.Server{
		Addr:         s.addr,
		Handler:      s.Handler(),
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
	}
	errCh := make(chan error, 1)
	go func() {
		s.logger.Printf("projection-query serving on %s", s.addr)
		errCh <- srv.ListenAndServe()
	}()
	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
		shutCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		return srv.Shutdown(shutCtx)
	}
}

func (s *QueryServer) handleState(w http.ResponseWriter, r *http.Request) {
	domain, ok := parseDomain(r.URL.Query().Get("domain"))
	if !ok {
		writeErr(w, http.StatusBadRequest, fmt.Sprintf("unknown domain %q", r.URL.Query().Get("domain")))
		return
	}
	subject := strings.TrimSpace(r.URL.Query().Get("subject"))
	if subject == "" {
		writeErr(w, http.StatusBadRequest, "missing subject")
		return
	}
	state, err := s.proj.ReadDerivedState(r.Context(), domain, subject)
	if err != nil {
		s.logger.Printf("projection-query error domain=%s subject=%s err=%v", domain, subject, err)
		writeErr(w, http.StatusInternalServerError, "read projection state")
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{"state": state})
}

// parseDomain maps a raw domain query value to a canonical projection.Domain.
func parseDomain(raw string) (projection.Domain, bool) {
	switch strings.TrimSpace(raw) {
	case "foundation":
		return projection.DomainFoundation, true
	case "legitimacy":
		return projection.DomainLegitimacy, true
	case "digitalkey":
		return projection.DomainDigitalKey, true
	case "ota":
		return projection.DomainOTA, true
	case "v2x":
		return projection.DomainV2X, true
	case "evidence":
		return projection.DomainEvidence, true
	case "transition":
		return projection.DomainTransition, true
	default:
		return "", false
	}
}

func writeErr(w http.ResponseWriter, code int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(map[string]interface{}{"error": msg})
}

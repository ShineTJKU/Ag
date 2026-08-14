// Package operatoraudit provides the unified operator-audit writer for
// operator_audit_logs with full actor attribution (PRE-CPDL-AUDIT-04).
//
// Problem being closed: the previous audit call sites either omitted the actor
// entirely (actor_id/actor_username stayed NULL), wrote actor_id=0, or
// fire-and-forgot the INSERT so a failed audit write was silently swallowed.
//
// Design:
//   - AuditPrincipal carries actor_id / actor_username / actor_type with the
//     enumerated actor types USER | SERVICE | WORKER | SYSTEM. A background
//     worker must never impersonate an administrator: it writes
//     actor_type=WORKER with a service-scoped username (e.g. service:v2x-worker).
//   - AuditEntry carries the audited operation (action/status/target/reason/
//     request_path/operation_id).
//   - Writer offers four failure semantics:
//       Record            — best-effort (low-risk telemetry): errors are logged
//                            loudly, never silently swallowed.
//       RecordStrict      — high-risk governance mutation: the caller MUST fail
//                            the request when an error is returned.
//       RecordInTx        — atomic with the caller's DB mutation (same tx).
//       RecordChainInTx +
//       MarkChainResult   — chain actions: REQUESTED row inside the mutation tx,
//                            then transitioned to SUCCEEDED/FAILED after the
//                            on-chain action resolves. The REQUESTED row already
//                            guarantees the audit trail; a failed status update
//                            is logged loudly.
package operatoraudit

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
)

// ActorType classifies who performed the audited operation.
type ActorType string

const (
	// ActorTypeUser is an authenticated console/API operator (JWT claims).
	ActorTypeUser ActorType = "USER"
	// ActorTypeService is a first-party cloud service acting on behalf of the
	// platform (e.g. the OTA distribution service).
	ActorTypeService ActorType = "SERVICE"
	// ActorTypeWorker is a background worker / gateway-originated automation.
	// A worker never impersonates an administrator.
	ActorTypeWorker ActorType = "WORKER"
	// ActorTypeSystem is an unauthenticated/system-level action with no
	// resolvable human or service identity.
	ActorTypeSystem ActorType = "SYSTEM"
)

// AuditPrincipal identifies the actor of an audited operation.
type AuditPrincipal struct {
	// ActorID is the users.id when ActorType is USER; 0 otherwise (workers,
	// services and system actors have no users row).
	ActorID int64
	// ActorUsername is the users.username for USER actors or a stable
	// service-scoped identifier (e.g. service:v2x-worker) otherwise. It must
	// never be empty on a persisted row.
	ActorUsername string
	// ActorType is one of USER | SERVICE | WORKER | SYSTEM.
	ActorType ActorType
}

// AuditEntry describes one audited operation.
type AuditEntry struct {
	Action      string // e.g. digital_key.request.decided
	Status      string // success | failure | REQUESTED | SUCCEEDED | FAILED
	TargetType  string // e.g. request / grant / entity / campaign
	TargetID    string
	Reason      string
	RequestPath string
	OperationID string // operations.operation_id when available
}

// execer abstracts *sql.DB and *sql.Tx so the insert can run standalone or
// inside the caller's transaction.
type execer interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
}

// Writer persists operator audit entries into operator_audit_logs.
type Writer struct {
	db *sql.DB
}

// NewWriter builds a Writer. A nil db is tolerated: Record becomes a no-op and
// the strict methods return an explicit error so the caller can fail loudly.
func NewWriter(db *sql.DB) *Writer {
	return &Writer{db: db}
}

// Record writes a best-effort audit entry (low-risk telemetry). Failures are
// logged loudly and returned, but never crash the caller.
func (w *Writer) Record(ctx context.Context, e AuditEntry, p AuditPrincipal) error {
	if w == nil || w.db == nil {
		return nil
	}
	if err := w.insert(ctx, w.db, e, p); err != nil {
		slog.Error("operatoraudit: best-effort audit write failed",
			"action", e.Action, "error", err.Error())
		return err
	}
	return nil
}

// RecordStrict writes a high-risk audit entry. The caller MUST fail the
// request when an error is returned — a high-risk governance mutation without
// its audit record is never silently accepted.
func (w *Writer) RecordStrict(ctx context.Context, e AuditEntry, p AuditPrincipal) error {
	if w == nil || w.db == nil {
		return fmt.Errorf("operatoraudit: writer not configured (action=%s)", e.Action)
	}
	return w.insert(ctx, w.db, e, p)
}

// RecordInTx writes the audit entry inside the caller's transaction so the DB
// mutation and its audit row commit atomically.
func (w *Writer) RecordInTx(ctx context.Context, tx *sql.Tx, e AuditEntry, p AuditPrincipal) error {
	if tx == nil {
		return fmt.Errorf("operatoraudit: nil tx (action=%s)", e.Action)
	}
	return w.insert(ctx, tx, e, p)
}

// RecordChainInTx writes a REQUESTED audit row inside the caller's transaction
// and returns the new row id so the caller can transition it with
// MarkChainResult once the on-chain action resolves. The REQUESTED row inside
// the mutation tx guarantees the audit trail is never lost.
func (w *Writer) RecordChainInTx(ctx context.Context, tx *sql.Tx, e AuditEntry, p AuditPrincipal) (int64, error) {
	if tx == nil {
		return 0, fmt.Errorf("operatoraudit: nil tx (action=%s)", e.Action)
	}
	e.Status = "REQUESTED"
	res, err := w.insertResult(ctx, tx, e, p)
	if err != nil {
		return 0, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("operatoraudit: last insert id (action=%s): %w", e.Action, err)
	}
	return id, nil
}

// MarkChainResult transitions an existing audit row (REQUESTED) to the given
// status (SUCCEEDED/FAILED) after the chain action resolves, appending a
// machine-readable suffix to the reason. The row already exists, so a failed
// update is logged loudly but never loses the trail.
func (w *Writer) MarkChainResult(ctx context.Context, rowID int64, status, reasonSuffix string) error {
	if w == nil || w.db == nil {
		return fmt.Errorf("operatoraudit: writer not configured (row=%d)", rowID)
	}
	if _, err := w.db.ExecContext(ctx, `
		UPDATE operator_audit_logs
		SET status = ?, reason = CONCAT(COALESCE(reason, ''), ?)
		WHERE id = ?
	`, status, reasonSuffix, rowID); err != nil {
		slog.Error("operatoraudit: chain status update failed",
			"row_id", rowID, "status", status, "error", err.Error())
		return err
	}
	return nil
}

// insert runs the canonical operator_audit_logs INSERT.
func (w *Writer) insert(ctx context.Context, ex execer, e AuditEntry, p AuditPrincipal) error {
	_, err := w.insertResult(ctx, ex, e, p)
	return err
}

// insertResult normalizes the principal/entry and executes the INSERT.
func (w *Writer) insertResult(ctx context.Context, ex execer, e AuditEntry, p AuditPrincipal) (sql.Result, error) {
	actorID := p.ActorID
	actorUsername := p.ActorUsername
	actorType := p.ActorType
	if actorType == "" {
		actorType = ActorTypeSystem
	}
	if actorUsername == "" {
		actorUsername = "system"
		actorType = ActorTypeSystem
	}
	// Resolve the real users.id for USER actors (JWT claims carry only the
	// username). A lookup miss keeps actor_id NULL/0 but actor_username is
	// always populated — the acceptance invariant is "actor must not be NULL".
	if actorType == ActorTypeUser && actorID == 0 && w.db != nil {
		var uid int64
		if err := w.db.QueryRowContext(ctx,
			`SELECT id FROM users WHERE username = ?`, actorUsername).Scan(&uid); err == nil {
			actorID = uid
		}
	}

	status := e.Status
	if status == "" {
		status = "success"
	}
	var actorIDArg any
	if actorID != 0 {
		actorIDArg = actorID
	}
	var reasonArg any
	if e.Reason != "" {
		reasonArg = e.Reason
	}
	var opIDArg any
	if e.OperationID != "" {
		opIDArg = e.OperationID
	}

	return ex.ExecContext(ctx, `
		INSERT INTO operator_audit_logs
			(action, status, actor_id, actor_username, actor_type, target_type, target_id,
			 reason, request_path, operation_id, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, NOW())
	`, e.Action, status, actorIDArg, actorUsername, string(actorType),
		e.TargetType, e.TargetID, reasonArg, e.RequestPath, opIDArg)
}

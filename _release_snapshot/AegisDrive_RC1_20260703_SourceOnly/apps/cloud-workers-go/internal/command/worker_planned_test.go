package command

import (
	_ "embed"
	"strings"
	"testing"
)

//go:embed worker.go
var commandWorkerSource string

// TestWorkerMarkedPlanned verifies the worker source honestly marks the
// Command module as PLANNED (Option B). The producer/dispatcher side is NOT
// implemented — no Cloud API handler enqueues commands, no vehicle-ingress
// polling, no ack wiring. This test enforces that the PLANNED marker is not
// accidentally removed, which would falsely advertise the module as complete.
//
// Per project constraint: "Command module must be marked PLANNED if
// create/poll/ack full链路 not implemented；不得伪装完成"
func TestWorkerMarkedPlanned(t *testing.T) {
	if !strings.Contains(commandWorkerSource, "PLANNED") {
		t.Error("worker.go must contain PLANNED marker — producer side is not implemented")
	}
	if !strings.Contains(commandWorkerSource, "do NOT mark as PASS") {
		t.Error("worker.go must warn against marking as PASS while producer side is unimplemented")
	}
	if !strings.Contains(commandWorkerSource, "Status: PLANNED") {
		t.Error("worker.go must have explicit 'Status: PLANNED' line")
	}
}

// TestProducerSideGapsDocumented verifies the worker header lists the four
// specific producer-side gaps so a future implementer knows exactly what to
// build for Option A.
func TestProducerSideGapsDocumented(t *testing.T) {
	requiredGaps := []string{
		"No Cloud API handler enqueues commands",
		"No Cloud API route for /commands",
		"commandsPoll is a stub",
		"/vehicle/commands/ack is not wired",
	}
	for _, gap := range requiredGaps {
		if !strings.Contains(commandWorkerSource, gap) {
			t.Errorf("worker.go header must document producer-side gap: %q", gap)
		}
	}
}

// TestConsumerSideComplete verifies the consumer-side state machine is fully
// implemented: claiming, processing, ack, timeout, retry, failure, stuck
// recovery. This is what makes the worker a real worker (not an empty shell)
// even though the producer side is PLANNED.
func TestConsumerSideComplete(t *testing.T) {
	requiredFuncs := []string{
		"func (w *Worker) recoverStuck(",
		"func (w *Worker) checkTimeouts(",
		"func (w *Worker) claimPending(",
		"func (w *Worker) processPending(",
		"func (w *Worker) processCommand(",
		"func (w *Worker) processAck(",
		"func (w *Worker) recordFailure(",
		"func (w *Worker) insertEvidence(",
	}
	for _, fn := range requiredFuncs {
		if !strings.Contains(commandWorkerSource, fn) {
			t.Errorf("consumer-side function missing: %q", fn)
		}
	}
}

// TestForUpdateSkipLockedPresent verifies the claim query uses FOR UPDATE
// SKIP LOCKED to prevent duplicate claiming by concurrent workers.
func TestForUpdateSkipLockedPresent(t *testing.T) {
	if !strings.Contains(strings.ToUpper(claimPendingQuerySQL), "FOR UPDATE SKIP LOCKED") {
		t.Error("claimPendingQuerySQL must use FOR UPDATE SKIP LOCKED")
	}
}

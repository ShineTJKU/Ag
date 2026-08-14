package operationstate

import "testing"

// TestMatrix_StateXState proves the canonical transition matrix: every legal
// forward edge PASSES, every reverse / terminal-escape / unknown edge FAILS.
func TestMatrix_StateXState(t *testing.T) {
	states := AllStates()
	if len(states) != 16 {
		t.Fatalf("canonical vocabulary must be 16 states, got %d: %v", len(states), states)
	}
	// entry + terminals
	if !IsEntry(Received) {
		t.Fatalf("entry must be RECEIVED")
	}
	for _, s := range []string{Received, Authorizing} {
		if IsTerminal(s) {
			t.Fatalf("%s must not be terminal", s)
		}
	}
	for _, s := range []string{Completed, Blocked, Failed} {
		if !IsTerminal(s) {
			t.Fatalf("%s must be terminal", s)
		}
	}

	for _, from := range states {
		for _, to := range states {
			legal := CanTransition(from, to)
			if from == to {
				if legal {
					t.Fatalf("same-state %s must not be a legal transition (idempotent no-op at service layer)", from)
				}
				continue
			}
			if IsTerminal(from) {
				if legal {
					t.Fatalf("terminal %s must not advance to %s", from, to)
				}
				continue
			}
			// non-terminal from: exactly the forward-order edges are legal
			want := orderIndex[to] > orderIndex[from]
			if legal != want {
				t.Fatalf("%s -> %s: got legal=%v want %v", from, to, legal, want)
			}
		}
	}
}

func TestValidateTransition(t *testing.T) {
	if err := ValidateTransition(Received, Evidenced); err != nil {
		t.Fatalf("RECEIVED->EVIDENCED (production evidence jump) must be legal: %v", err)
	}
	if err := ValidateTransition(Evidenced, Settled); err != nil {
		t.Fatalf("EVIDENCED->SETTLED (settlement worker) must be legal: %v", err)
	}
	if err := ValidateTransition(Settled, Transitioned); err != nil {
		t.Fatalf("SETTLED->TRANSITIONED (worker) must be legal: %v", err)
	}
	if err := ValidateTransition(Transitioned, Completed); err != nil {
		t.Fatalf("TRANSITIONED->COMPLETED (worker) must be legal: %v", err)
	}
	for _, bad := range [][2]string{
		{Completed, Received}, // reverse + terminal escape
		{Blocked, Failed},     // terminal escape
		{Evidenced, Received}, // reverse
		{"REQUESTED", Received},
		{Received, "PENDING"},
	} {
		if err := ValidateTransition(bad[0], bad[1]); err == nil {
			t.Fatalf("illegal edge %s -> %s must be rejected", bad[0], bad[1])
		}
	}
}

package authorityruntime

import "testing"

// TestLeaseAdapterNilFailsClosed proves a LeaseAdapter without a bound reader
// rejects the unlock (never a fabricated allow; the D2 fail-closed contract).
func TestLeaseAdapterNilFailsClosed(t *testing.T) {
	a := NewLeaseAdapter(nil)
	ok, err := a.ValidateLease("some-device")
	if err != nil {
		t.Fatalf("nil adapter should not error, got %v", err)
	}
	if ok {
		t.Fatalf("nil reader must DENY the next unlock (fail-closed), got allow")
	}
}

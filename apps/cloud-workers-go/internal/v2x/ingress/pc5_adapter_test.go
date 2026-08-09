package ingress

import (
	"context"
	"errors"
	"testing"
)

// TestFuturePC5AdapterFailClosed asserts the PC5/802.11p external boundary
// refuses every observation with ErrNotSupported (it does not fake PHY/MAC).
func TestFuturePC5AdapterFailClosed(t *testing.T) {
	a := NewFuturePC5Adapter()
	err := a.Ingest(context.Background(), sampleMsg())
	if err == nil {
		t.Fatal("PC5 adapter must reject observations (external boundary)")
	}
	if !errors.Is(err, ErrNotSupported) {
		t.Fatalf("want ErrNotSupported, got %v", err)
	}
}

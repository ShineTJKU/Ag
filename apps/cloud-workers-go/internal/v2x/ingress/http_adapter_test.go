package ingress

import (
	"context"
	"testing"
)

// TestHttpAdapterVerified asserts the HTTP adapter forwards an observation
// that vehicle-ingress already signature-verified.
func TestHttpAdapterVerified(t *testing.T) {
	port := &recordingPort{}
	adapter := NewHttpV2XAdapter(port)
	m := sampleMsg()
	m.SigVerified = true
	if err := adapter.Ingest(context.Background(), m); err != nil {
		t.Fatalf("Ingest: %v", err)
	}
	if port.count() != 1 {
		t.Fatalf("port received %d, want 1", port.count())
	}
}

// TestHttpAdapterRejectsMissingFields asserts the HTTP adapter is fail-closed
// on an observation missing admission-required fields.
func TestHttpAdapterRejectsMissingFields(t *testing.T) {
	port := &recordingPort{}
	adapter := NewHttpV2XAdapter(port)
	m := sampleMsg()
	m.Payload = ""
	if err := adapter.Ingest(context.Background(), m); err == nil {
		t.Fatal("expected missing-payload rejection")
	}
	if port.count() != 0 {
		t.Fatalf("port should receive nothing on rejection, got %d", port.count())
	}
}

// TestHttpAdapterVerifiedRequiresSignature asserts the HTTP adapter refuses to
// claim verification of a signature-absent message (fail-closed).
func TestHttpAdapterVerifiedRequiresSignature(t *testing.T) {
	port := &recordingPort{}
	adapter := NewHttpV2XAdapter(port)
	m := sampleMsg()
	m.SigVerified = true
	m.Signature = ""
	if err := adapter.Ingest(context.Background(), m); err == nil {
		t.Fatal("expected SigVerified-without-signature rejection")
	}
	if port.count() != 0 {
		t.Fatalf("port should receive nothing, got %d", port.count())
	}
}

// TestHttpAdapterNilPort asserts nil port is reported.
func TestHttpAdapterNilPort(t *testing.T) {
	adapter := NewHttpV2XAdapter(nil)
	if err := adapter.Ingest(context.Background(), sampleMsg()); err == nil {
		t.Fatal("expected nil port error")
	}
}

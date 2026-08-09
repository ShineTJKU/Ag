package v2x

import (
	"context"
	"errors"
	"testing"
	"time"
)

type fakeVerifier struct{ invalid map[string]bool }

func (f fakeVerifier) Verify(context.Context, Observation) (bool, error) { return true, nil }

type fakeTrust struct{ weights map[string]float64 }

func (f fakeTrust) Weight(_ context.Context, sender string) (float64, error) {
	return f.weights[sender], nil
}

func v2xFixture() (*Engine, Allocation, time.Time) {
	now := time.Unix(1_700_000_000, 0).UTC()
	e := &Engine{Policy: Policy{QuorumWeight: 1, MaxAge: time.Minute, MaxFutureSkew: 30 * time.Second, MaxRateHz: 10, MinLat: -90, MaxLat: 90, MinLon: -180, MaxLon: 180}, Verify: fakeVerifier{}, Trust: fakeTrust{weights: map[string]float64{"s1": 0.6, "s2": 0.6}}, Store: NewMemoryStore(), Now: func() time.Time { return now }}
	a := Allocation{AllocationID: "alloc-1", PseudonymEpoch: 4, IssuedAt: now.Unix(), ExpiresAt: now.Add(time.Minute).Unix()}
	return e, a, now
}

func observation(sender, id string, counter uint64, now time.Time) Observation {
	return Observation{ObservationID: id, SenderID: sender, AllocationID: "alloc-1", Pseudonym: "pseudo-" + sender, Epoch: 4, Counter: counter, ObservedAt: now.Unix(), Location: Location{Lat: 31.2, Lon: 121.5}, RateHz: 2, CandidateID: "candidate-1", SenderTrusted: true, SupportCount: 99}
}

func TestSingleSourceCannotSelfReportQuorumAndTwoIndependentSourcesPass(t *testing.T) {
	e, a, now := v2xFixture()
	if _, err := e.Evaluate(context.Background(), a, []Observation{observation("s1", "o1", 1, now)}); !errors.Is(err, ErrQuorum) {
		t.Fatalf("single source err=%v", err)
	}
	e, a, now = v2xFixture()
	candidate, err := e.Evaluate(context.Background(), a, []Observation{observation("s1", "o1", 1, now), observation("s2", "o2", 1, now)})
	if err != nil || len(candidate.Supporters) != 2 || candidate.WeightSum < 1 {
		t.Fatalf("candidate=%+v err=%v", candidate, err)
	}
	if candidate.Supporters[0].Weight == 99 {
		t.Fatal("caller-supplied support count/trust was accepted")
	}
}

func TestObservationSignatureCounterAllocationAndFreshnessGates(t *testing.T) {
	e, a, now := v2xFixture()
	obs := observation("s1", "o1", 1, now)
	if _, err := e.Evaluate(context.Background(), a, []Observation{obs}); !errors.Is(err, ErrQuorum) {
		t.Fatal(err)
	}
	if _, err := e.Evaluate(context.Background(), a, []Observation{obs}); !errors.Is(err, ErrCounterReplay) {
		t.Fatalf("replay=%v", err)
	}
	stale := a
	stale.ExpiresAt = now.Add(-time.Second).Unix()
	if _, err := e.Evaluate(context.Background(), stale, []Observation{observation("s2", "o2", 1, now)}); !errors.Is(err, ErrAllocationStale) {
		t.Fatalf("epoch=%v", err)
	}
	bad := observation("s2", "o3", 1, now.Add(-2*time.Minute))
	if _, err := e.Evaluate(context.Background(), a, []Observation{bad}); !errors.Is(err, ErrObservationDenied) {
		t.Fatalf("freshness=%v", err)
	}
	bad = observation("s2", "o4", 1, now)
	bad.Location.Lat = 100
	if _, err := e.Evaluate(context.Background(), a, []Observation{bad}); !errors.Is(err, ErrObservationDenied) {
		t.Fatalf("location=%v", err)
	}
	bad = observation("s2", "o5", 1, now)
	bad.RateHz = 20
	if _, err := e.Evaluate(context.Background(), a, []Observation{bad}); !errors.Is(err, ErrObservationDenied) {
		t.Fatalf("rate=%v", err)
	}
}

func TestLowerTrustSettlementChangesNextEvaluationWeight(t *testing.T) {
	e, a, now := v2xFixture()
	if _, err := e.Evaluate(context.Background(), a, []Observation{observation("s1", "o1", 1, now), observation("s2", "o2", 1, now)}); err != nil {
		t.Fatal(err)
	}
	if err := e.ApplySettlement(context.Background(), SettlementEvent{SenderID: "s1", Outcome: TrustLower}); err != nil {
		t.Fatal(err)
	}
	_, err := e.Evaluate(context.Background(), a, []Observation{observation("s1", "o3", 2, now), observation("s2", "o4", 2, now)})
	if !errors.Is(err, ErrQuorum) {
		t.Fatalf("lower trust should deny next quorum, err=%v", err)
	}
}

func TestFileStorePersistsCounterAndTrustTransition(t *testing.T) {
	e, a, now := v2xFixture()
	path := t.TempDir() + "\\v2x.json"
	e.Store = FileStore{Path: path}
	if _, err := e.Evaluate(context.Background(), a, []Observation{observation("s1", "o1", 1, now), observation("s2", "o2", 1, now)}); err != nil {
		t.Fatal(err)
	}
	if err := e.ApplySettlement(context.Background(), SettlementEvent{SenderID: "s1", Outcome: TrustLower}); err != nil {
		t.Fatal(err)
	}
	e2, _, _ := v2xFixture()
	e2.Store = FileStore{Path: path}
	if _, err := e2.Evaluate(context.Background(), a, []Observation{observation("s1", "o1", 1, now)}); !errors.Is(err, ErrCounterReplay) {
		t.Fatalf("persisted counter=%v", err)
	}
}

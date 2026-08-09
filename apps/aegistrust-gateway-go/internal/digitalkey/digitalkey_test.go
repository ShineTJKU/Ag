package digitalkey

import (
	"context"
	"errors"
	"testing"
	"time"

	protocol "aegisdrive/authorityprotocol"
)

type fakeAuthority struct{ calls int }

func (f *fakeAuthority) VerifyAndConsume(context.Context, protocol.SignedOperationEnvelope, protocol.AuthorityPermit) error {
	f.calls++
	return nil
}

type fakeLock struct{ unlocks int }

func (f *fakeLock) Unlock(context.Context, string) error { f.unlocks++; return nil }
func (f *fakeLock) Lock(context.Context, string) error   { return nil }

type fakeSink struct{ status ReceiptStatus }

func (f fakeSink) Reconcile(context.Context, Receipt) (ReceiptStatus, error) { return f.status, nil }

type fakeRecheck struct{ frozen bool }

func (f fakeRecheck) Recheck(context.Context, Lease) error {
	if f.frozen {
		return errors.New("frozen by settlement")
	}
	return nil
}

func leaseFixture() (protocol.SignedOperationEnvelope, protocol.AuthorityPermit, Lease, time.Time) {
	now := time.Unix(1_700_000_000, 0).UTC()
	return protocol.SignedOperationEnvelope{OperationID: "op-dk-1"}, protocol.AuthorityPermit{PermitID: "permit-dk-1", OperationID: "op-dk-1", VehicleID: "vehicle-1"}, Lease{LeaseID: "lease-1", OperationID: "op-dk-1", VehicleID: "vehicle-1", KeyID: "key-1", CounterFrom: 10, CounterTo: 11, IssuedAt: now.Unix(), ExpiresAt: now.Add(5 * time.Minute).Unix(), Status: LeaseActive}, now
}

func managerFixture(sink ReceiptSink) (*Manager, *fakeAuthority, *fakeLock, Lease, protocol.SignedOperationEnvelope, protocol.AuthorityPermit, time.Time) {
	env, permit, lease, now := leaseFixture()
	a := &fakeAuthority{}
	l := &fakeLock{}
	m := &Manager{Authority: a, Store: NewMemoryStore(), Lock: l, Sink: sink, Now: func() time.Time { return now }}
	return m, a, l, lease, env, permit, now
}

func TestOnlineLeaseAndOfflineCounterNonceUse(t *testing.T) {
	m, auth, lock, lease, env, permit, _ := managerFixture(fakeSink{status: ReceiptAcked})
	if _, err := m.IssueOnlineLease(context.Background(), env, permit, lease); err != nil {
		t.Fatal(err)
	}
	if auth.calls != 1 {
		t.Fatalf("authority calls=%d", auth.calls)
	}
	r, err := m.Unlock(context.Background(), UseRequest{LeaseID: lease.LeaseID, Nonce: "n-1", Counter: 10})
	if err != nil || r.Status != ReceiptAcked || lock.unlocks != 1 {
		t.Fatalf("receipt=%+v err=%v unlocks=%d", r, err, lock.unlocks)
	}
	if _, err := m.Unlock(context.Background(), UseRequest{LeaseID: lease.LeaseID, Nonce: "n-1", Counter: 10}); !errors.Is(err, ErrLeaseReplay) {
		t.Fatalf("replay err=%v", err)
	}
	if _, err := m.Unlock(context.Background(), UseRequest{LeaseID: lease.LeaseID, Nonce: "n-2", Counter: 12}); !errors.Is(err, ErrLeaseReplay) {
		t.Fatalf("counter rollback/skip err=%v", err)
	}
}

func TestReceiptConflictDisputesLeaseAndSettlementFreezeDeniesNextUse(t *testing.T) {
	m, _, _, lease, env, permit, _ := managerFixture(fakeSink{status: ReceiptDisputed})
	if _, err := m.IssueOnlineLease(context.Background(), env, permit, lease); err != nil {
		t.Fatal(err)
	}
	if _, err := m.Unlock(context.Background(), UseRequest{LeaseID: lease.LeaseID, Nonce: "n-1", Counter: 10}); !errors.Is(err, ErrLeaseConflict) {
		t.Fatalf("conflict err=%v", err)
	}
	if _, err := m.Unlock(context.Background(), UseRequest{LeaseID: lease.LeaseID, Nonce: "n-2", Counter: 11}); !errors.Is(err, ErrLeaseConflict) {
		t.Fatalf("disputed next use err=%v", err)
	}

	m, _, _, lease, env, permit, _ = managerFixture(nil)
	if _, err := m.IssueOnlineLease(context.Background(), env, permit, lease); err != nil {
		t.Fatal(err)
	}
	if err := m.Freeze(context.Background(), lease.LeaseID); err != nil {
		t.Fatal(err)
	}
	if _, err := m.Unlock(context.Background(), UseRequest{LeaseID: lease.LeaseID, Nonce: "n-freeze", Counter: 10}); !errors.Is(err, ErrLeaseFrozen) {
		t.Fatalf("frozen err=%v", err)
	}
}

func TestOfflineStateSurvivesRestartAndExpiryDenies(t *testing.T) {
	env, permit, lease, now := leaseFixture()
	dir := t.TempDir()
	store := FileStore{Dir: dir}
	lock := &fakeLock{}
	m := &Manager{Authority: &fakeAuthority{}, Store: store, Lock: lock, Now: func() time.Time { return now }}
	if _, err := m.IssueOnlineLease(context.Background(), env, permit, lease); err != nil {
		t.Fatal(err)
	}
	if _, err := m.Unlock(context.Background(), UseRequest{LeaseID: lease.LeaseID, Nonce: "n-1", Counter: 10}); err != nil {
		t.Fatal(err)
	}
	// A new manager instance loads NextCounter=11; the used slot cannot be reused.
	m2 := &Manager{Store: store, Lock: lock, Now: func() time.Time { return now }}
	if _, err := m2.Unlock(context.Background(), UseRequest{LeaseID: lease.LeaseID, Nonce: "n-1", Counter: 10}); !errors.Is(err, ErrLeaseReplay) {
		t.Fatalf("restart replay err=%v", err)
	}
	expired := now.Add(6 * time.Minute)
	m2.Now = func() time.Time { return expired }
	if _, err := m2.Unlock(context.Background(), UseRequest{LeaseID: lease.LeaseID, Nonce: "n-2", Counter: 11}); !errors.Is(err, ErrLeaseDenied) {
		t.Fatalf("expired err=%v", err)
	}
}

func TestSettlementRecheckBlocksUnlockWithoutChangingLease(t *testing.T) {
	m, _, lock, lease, env, permit, _ := managerFixture(nil)
	m.Recheck = fakeRecheck{frozen: true}
	if _, err := m.IssueOnlineLease(context.Background(), env, permit, lease); err != nil {
		t.Fatal(err)
	}
	if _, err := m.Unlock(context.Background(), UseRequest{LeaseID: lease.LeaseID, Nonce: "n", Counter: 10}); !errors.Is(err, ErrLeaseDenied) {
		t.Fatalf("recheck err=%v", err)
	}
	if lock.unlocks != 0 {
		t.Fatalf("lock was called despite settlement deny")
	}
}

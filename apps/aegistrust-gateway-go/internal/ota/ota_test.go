package ota

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"testing"

	protocol "aegisdrive/authorityprotocol"
	"aegisdrive/aegistrust-gateway/internal/vehicle"
)

type fakePermit struct{ calls int }
func (f *fakePermit) VerifyAndConsume(context.Context, protocol.SignedOperationEnvelope, protocol.AuthorityPermit) error { f.calls++; return nil }

type fakeRecheck struct {
	 denyAccept bool
	 denyCommit bool
	 calls []RecheckPhase
}
func (f *fakeRecheck) Recheck(_ context.Context, _ protocol.AuthorityPermit, phase RecheckPhase) error {
	f.calls = append(f.calls, phase)
	if phase == PhaseAccept && f.denyAccept { return errors.New("revoked at accept") }
	if phase == PhaseCommit && f.denyCommit { return errors.New("revoked before commit") }
	return nil
}

type fakeVehicle struct {
	 current vehicle.Slot
	 writes int
	 failOnce bool
	 wrongAttestation bool
	 activated bool
}
func (f *fakeVehicle) CurrentSlot(context.Context) (vehicle.Slot, error) { return f.current, nil }
func (f *fakeVehicle) Prepare(context.Context, vehicle.Slot, string) error { return nil }
func (f *fakeVehicle) WriteChunk(context.Context, vehicle.Slot, int, []byte) error {
	f.writes++
	if f.failOnce { f.failOnce = false; return errors.New("simulated power loss") }
	return nil
}
func (f *fakeVehicle) Activate(context.Context, vehicle.Slot, string) error { f.activated = true; return nil }
func (f *fakeVehicle) Attest(_ context.Context, slot vehicle.Slot, hash string) (vehicle.Attestation, error) {
	if f.wrongAttestation { hash = "0xwrong" }
	return vehicle.Attestation{DeviceID: "vehicle-1", Slot: slot, PayloadHash: hash, Verified: true}, nil
}

func buildFixture(t *testing.T) (protocol.SignedOperationEnvelope, protocol.AuthorityPermit, Manifest, []Chunk, []byte) {
	t.Helper()
	cek := make([]byte, 32)
	if _, err := rand.Read(cek); err != nil { t.Fatal(err) }
	block, err := aes.NewCipher(cek); if err != nil { t.Fatal(err) }
	gcm, err := cipher.NewGCM(block); if err != nil { t.Fatal(err) }
	plains := [][]byte{[]byte("firmware-part-0"), []byte("firmware-part-1")}
	chunks := make([]Chunk, len(plains))
	h := sha256.New()
	for i, plain := range plains {
		nonce := make([]byte, gcm.NonceSize()); if _, err := rand.Read(nonce); err != nil { t.Fatal(err) }
		ciphertext := gcm.Seal(nil, nonce, plain, []byte(fmt.Sprintf("release-1:%d", i)))
		chunks[i] = Chunk{Index: i, Nonce: nonce, Ciphertext: ciphertext, PlainHash: digestBytes(plain)}
		h.Write(plain)
	}
	m := Manifest{ReleaseID: "release-1", Version: "1.0.0", ChunkSize: len(plains[0]), ChunkCount: len(chunks), PayloadHash: "0x" + hex.EncodeToString(h.Sum(nil)), Chunks: chunks}
	m.ManifestHash = manifestDigest(m)
	env := protocol.SignedOperationEnvelope{OperationID: "operation-ota-1"}
	permit := protocol.AuthorityPermit{PermitID: "permit-ota-1"}
	return env, permit, m, chunks, cek
}

func newEngine(recheck *fakeRecheck, v *fakeVehicle, store Store) (*Engine, *fakePermit) {
	p := &fakePermit{}
	return &Engine{Permit: p, Recheck: recheck, Vehicle: v, Store: store}, p
}

func TestInstallRunsThreeGatesAndUsesInactiveSlot(t *testing.T) {
	env, permit, m, chunks, cek := buildFixture(t)
	v := &fakeVehicle{current: vehicle.SlotA}
	r := &fakeRecheck{}
	e, p := newEngine(r, v, NewMemoryStore())
	state, err := e.Install(context.Background(), env, permit, m, cek, chunks)
	if err != nil { t.Fatal(err) }
	if state.Stage != StageComplete || state.TargetSlot != vehicle.SlotB || v.writes != 2 || !v.activated { t.Fatalf("unexpected result: %+v writes=%d", state, v.writes) }
	if p.calls != 1 || len(r.calls) != 3 || r.calls[0] != PhaseAccept || r.calls[1] != PhaseCommit || r.calls[2] != PhaseCommit { t.Fatalf("gate sequence=%v permit=%d", r.calls, p.calls) }
}

func TestRevokeAfterPermitBeforeAcceptDenies(t *testing.T) {
	env, permit, m, chunks, cek := buildFixture(t)
	v := &fakeVehicle{current: vehicle.SlotA}; r := &fakeRecheck{denyAccept: true}
	e, p := newEngine(r, v, NewMemoryStore())
	if _, err := e.Install(context.Background(), env, permit, m, cek, chunks); !errors.Is(err, ErrGateB) { t.Fatalf("err=%v", err) }
	if p.calls != 1 || v.writes != 0 { t.Fatalf("permit=%d writes=%d", p.calls, v.writes) }
}

func TestRevokeAfterAcceptBeforeFirstIrreversibleDenies(t *testing.T) {
	env, permit, m, chunks, cek := buildFixture(t)
	v := &fakeVehicle{current: vehicle.SlotA}; r := &fakeRecheck{denyCommit: true}
	e, _ := newEngine(r, v, NewMemoryStore())
	if _, err := e.Install(context.Background(), env, permit, m, cek, chunks); !errors.Is(err, ErrGateC) { t.Fatalf("err=%v", err) }
	if v.writes != 0 { t.Fatalf("writes=%d", v.writes) }
}

func TestTamperedChunkAndAttestationAreDenied(t *testing.T) {
	env, permit, m, chunks, cek := buildFixture(t)
	tampered := append([]Chunk(nil), chunks...)
	tampered[0].Ciphertext = append([]byte(nil), chunks[0].Ciphertext...)
	tampered[0].Ciphertext[0] ^= 0xff
	v := &fakeVehicle{current: vehicle.SlotA}; r := &fakeRecheck{}
	e, _ := newEngine(r, v, NewMemoryStore())
	if _, err := e.Install(context.Background(), env, permit, m, cek, tampered); !errors.Is(err, ErrChunk) { t.Fatalf("tampered chunk err=%v", err) }
	_, permit, m, chunks, cek = buildFixture(t)
	v = &fakeVehicle{current: vehicle.SlotA, wrongAttestation: true}; e, _ = newEngine(&fakeRecheck{}, v, NewMemoryStore())
	if _, err := e.Install(context.Background(), env, permit, m, cek, chunks); !errors.Is(err, ErrAttestation) { t.Fatalf("bad attestation err=%v", err) }
}

func TestFileStoreCrashRecoveryDoesNotReuseCompletedChunks(t *testing.T) {
	env, permit, m, chunks, cek := buildFixture(t)
	v := &fakeVehicle{current: vehicle.SlotA, failOnce: true}; r := &fakeRecheck{}
	store := FileStore{Dir: t.TempDir()}; e, p := newEngine(r, v, store)
	if _, err := e.Install(context.Background(), env, permit, m, cek, chunks); err == nil { t.Fatal("simulated crash must fail first attempt") }
	if _, err := e.Install(context.Background(), env, permit, m, cek, chunks); err != nil { t.Fatal(err) }
	if p.calls != 1 || v.writes != 3 { t.Fatalf("permit=%d writes=%d; expected one permit and retry of failed chunk", p.calls, v.writes) }
}

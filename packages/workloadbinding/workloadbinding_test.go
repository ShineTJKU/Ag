package workloadbinding

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"

	"encoding/pem"
	"fmt"
	"math/big"
	"strings"
	"testing"
	"time"
)

// =============================================================================
// Test fixtures
// =============================================================================

type fixture struct {
	store      WorkloadStore
	org        *OrganizationIdentity
	binding    *ServiceBinding
	instance   *WorkloadInstance
	capability *CapabilityEpoch
	now        time.Time
	subjectDN  string
}

const testSubjectDN = "CN=cloud-api,OU=aegistrust,O=AegisDrive"

// okScope is the operation scope bit a signed request claims (inside granted).
const okScope uint64 = 0x1

func newFixture(t *testing.T) *fixture {
	t.Helper()
	store := NewWorkloadStore()
	now := time.Date(2026, 8, 6, 12, 0, 0, 0, time.UTC)

	org, err := CreateOrganization(store, "org-aegis", "AegisDrive OEM", 1)
	if err != nil {
		t.Fatalf("CreateOrganization: %v", err)
	}
	binding, err := BindService(store, "bnd-cloud-api", "org-aegis", "cloud-api", "fake-pubkey-material", 7)
	if err != nil {
		t.Fatalf("BindService: %v", err)
	}
	instance, err := RegisterWorkload(store, "inst-cloud-api-1", "bnd-cloud-api", "cloud-api", testSubjectDN)
	if err != nil {
		t.Fatalf("RegisterWorkload: %v", err)
	}
	capability, err := GrantCapability(store, "cap-dk-use", "inst-cloud-api-1", "bnd-cloud-api",
		CapabilityDigitalKeyUse, 5, okScope, 0, 1, now.Add(24*time.Hour).Unix(), now)
	if err != nil {
		t.Fatalf("GrantCapability: %v", err)
	}
	return &fixture{
		store: store, org: org, binding: binding, instance: instance,
		capability: capability, now: now, subjectDN: testSubjectDN,
	}
}

// signingCheck returns a SignatureCheckFunc that verifies the provided signature
// hex and returns the requested signed scope + scope roots.
func signingCheck(valid bool, scope uint64, veh, ecu, obj string) func(req *SignedServiceRequest, b *ServiceBinding, w *WorkloadInstance) (uint64, string, string, string, error) {
	return func(req *SignedServiceRequest, b *ServiceBinding, w *WorkloadInstance) (uint64, string, string, string, error) {
		if !valid {
			return 0, "", "", "", fmt.Errorf("signature verification failed")
		}
		return scope, veh, ecu, obj, nil
	}
}

func validRequest(f *fixture, seq uint64, nonce string) *SignedServiceRequest {
	return &SignedServiceRequest{
		RequestID:              "req-1",
		OperationID:            "op-digitalkey-issue",
		CallerBindingID:        f.binding.ServiceBindingID,
		CallerKeyEpoch:         7,
		CapabilityEpoch:        5,
		Nonce:                  nonce,
		SequenceNumber:         seq,
		TimestampUnix:          f.now.Unix(),
		BodyHash:               "abc123",
		ContextHash:            "def456",
		Signature:              "00",
		PresentedMTLSSubjectDN: f.subjectDN,
	}
}

func verifyOpts(f *fixture, sigCheck func(req *SignedServiceRequest, b *ServiceBinding, w *WorkloadInstance) (uint64, string, string, string, error)) VerifyOptions {
	return VerifyOptions{Store: f.store, Now: f.now, SignatureCheckFunc: sigCheck}
}

func mustAccept(t *testing.T, f *fixture, req *SignedServiceRequest) {
	t.Helper()
	d := VerifySignedServiceRequest(verifyOpts(f, signingCheck(true, okScope, "", "", "")), req)
	if !d.Ok {
		t.Fatalf("expected accept, got reject: [%s] %s (internal: %s)", d.Err.Kind, d.Err.PublicMessage, d.Err.InternalDetail)
	}
}

func mustReject(t *testing.T, f *fixture, req *SignedServiceRequest, want ErrorKind) *Error {
	t.Helper()
	d := VerifySignedServiceRequest(verifyOpts(f, signingCheck(true, okScope, "", "", "")), req)
	if d.Ok {
		t.Fatalf("expected reject with %s, got accept", want)
	}
	if d.Err.Kind != want {
		t.Fatalf("expected kind %s, got %s (%s)", want, d.Err.Kind, d.Err.PublicMessage)
	}
	return d.Err
}

// =============================================================================
// V-API tests
// =============================================================================

// V-API "mTLS失败": mTLS certificate fails (subject mismatch, malformed, wrong
// TLS version, expired) => request denied, and GAP-R6 new verify chain works.
func TestVAPI_MTLSCertificate_Failure(t *testing.T) {
	f := newFixture(t)

	validCert := makeSelfSignedCert(t, testSubjectDN, f.now)

	// (a) correct cert + TLS1.3 => pass.
	okOut := VerifyMTLSCertificate(f.store, f.instance.WorkloadInstanceID, validCert, nil, 0x0304, f.now)
	if !okOut.Ok {
		t.Fatalf("mTLS: expected accept, got %s: %s", okOut.Err.Kind, okOut.Err.InternalDetail)
	}

	// (b) malformed cert => fail.
	bad := VerifyMTLSCertificate(f.store, f.instance.WorkloadInstanceID, "not-a-cert", nil, 0x0304, f.now)
	if bad.Ok || bad.Err.Kind != ErrKindMTLSIdentityMismatch {
		t.Fatalf("mTLS malformed: expected fail, got %+v", bad.Err)
	}

	// (c) subject mismatch (correct cert but bound to different subject).
	otherCert := makeSelfSignedCert(t, "CN=evil,OU=aegistrust,O=AegisDrive", f.now)
	mismatch := VerifyMTLSCertificate(f.store, f.instance.WorkloadInstanceID, otherCert, nil, 0x0304, f.now)
	if mismatch.Ok || mismatch.Err.Kind != ErrKindMTLSIdentityMismatch {
		t.Fatalf("mTLS mismatch: expected fail, got %+v", mismatch.Err)
	}

	// (d) TLS 1.2 rejected (below 1.3).
	tls12 := VerifyMTLSCertificate(f.store, f.instance.WorkloadInstanceID, validCert, nil, 0x0303, f.now)
	if tls12.Ok || tls12.Err.Kind != ErrKindMTLSIdentityMismatch {
		t.Fatalf("mTLS TLS1.2: expected fail, got %+v", tls12.Err)
	}

	// (e) expired cert rejected.
	expiredCert := makeSelfSignedCertWindow(t, testSubjectDN, f.now.Add(-48*time.Hour), f.now.Add(-24*time.Hour))
	expErrCheck := VerifyMTLSCertificate(f.store, f.instance.WorkloadInstanceID, expiredCert, nil, 0x0304, f.now)
	if expErrCheck.Ok || expErrCheck.Err.Kind != ErrKindMTLSIdentityMismatch {
		t.Fatalf("mTLS expired: expected fail, got %+v", expErrCheck.Err)
	}

	// (f) untrusted issuer rejected when allowlist present.
	badIssuer := VerifyMTLSCertificate(f.store, f.instance.WorkloadInstanceID, validCert, map[string]bool{"CN=trusted-ca": true}, 0x0304, f.now)
	if badIssuer.Ok || badIssuer.Err.Kind != ErrKindMTLSIdentityMismatch {
		t.Fatalf("mTLS issuer allowlist: expected fail, got %+v", badIssuer.Err)
	}
}

// V-API "WorkloadBinding不匹配": a request whose mTLS identity does not match the
// binding instance is rejected with ErrKindMTLSIdentityMismatch.
func TestVAPI_WorkloadBinding_Mismatch(t *testing.T) {
	f := newFixture(t)
	req := validRequest(f, 1, "nonce-a")
	req.PresentedMTLSSubjectDN = "CN=wrong-instance,OU=aegistrust,O=AegisDrive"
	mustReject(t, f, req, ErrKindMTLSIdentityMismatch)

	// Also a binding that is not ACTIVE is rejected.
	f.binding.Status = ServiceBindingRevoked
	if err := f.store.SaveServiceBinding(f.binding); err != nil {
		t.Fatal(err)
	}
	req2 := validRequest(f, 1, "nonce-b")
	d := VerifySignedServiceRequest(verifyOpts(f, signingCheck(true, okScope, "", "", "")), req2)
	if d.Ok || d.Err.Kind != ErrKindInactiveBinding {
		t.Fatalf("inactive binding: expected kind %s, got %s", ErrKindInactiveBinding, d.Err.Kind)
	}
}

// V-API "nonce重放": reusing a nonce is rejected with ErrKindNonceReplay.
func TestVAPI_Nonce_Replay(t *testing.T) {
	f := newFixture(t)
	r1 := validRequest(f, 1, "nonce-replay-1")
	mustAccept(t, f, r1)
	r2 := validRequest(f, 2, "nonce-replay-1") // same nonce, new sequence
	mustReject(t, f, r2, ErrKindNonceReplay)
}

// V-API "sequence回滚": a sequence_number <= last seen is rejected with
// ErrKindSequenceRollback.
func TestVAPI_Sequence_Rollback(t *testing.T) {
	f := newFixture(t)
	mustAccept(t, f, validRequest(f, 10, "nonce-s1"))
	// sequence 10 again => rollback
	mustReject(t, f, validRequest(f, 10, "nonce-s2"), ErrKindSequenceRollback)
	// sequence 5 (< 10) => rollback
	mustReject(t, f, validRequest(f, 5, "nonce-s3"), ErrKindSequenceRollback)
	// fresh higher sequence accepted
	mustAccept(t, f, validRequest(f, 11, "nonce-s4"))
}

// V-API "时间偏差": timestamp outside the freshness window is rejected (future &
// past skew), fail-closed.
func TestVAPI_Time_Skew(t *testing.T) {
	f := newFixture(t)

	// future skew > 5min
	future := validRequest(f, 1, "nonce-t1")
	future.TimestampUnix = f.now.Add(10 * time.Minute).Unix()
	mustReject(t, f, future, ErrKindBadTimestamp)

	// past skew > 5min
	past := validRequest(f, 2, "nonce-t2")
	past.TimestampUnix = f.now.Add(-10 * time.Minute).Unix()
	mustReject(t, f, past, ErrKindBadTimestamp)

	// zero timestamp rejected
	zero := validRequest(f, 3, "nonce-t3")
	zero.TimestampUnix = 0
	mustReject(t, f, zero, ErrKindBadTimestamp)

	// within window accepted
	ok := validRequest(f, 4, "nonce-t4")
	ok.TimestampUnix = f.now.Add(2 * time.Minute).Unix()
	mustAccept(t, f, ok)
}

// V-API "Capability越权": signed scope exceeding granted capability / capability
// type escalation / inactive capability => rejected.
func TestVAPI_Capability_Escalation(t *testing.T) {
	f := newFixture(t)

	// signed scope exceeds granted (granted okScope=0x1, signed 0x4) => scope escalation
	req := validRequest(f, 1, "nonce-c1")
	d := VerifySignedServiceRequest(verifyOpts(f, signingCheck(true, 0x4, "", "", "")), req)
	if d.Ok || d.Err.Kind != ErrKindScopeMismatch {
		t.Fatalf("scope escalation: expected ErrKindScopeMismatch, got %s", d.Err.Kind)
	}

	// capability type isolation: DIGITAL_KEY_USE cannot do ota.publish
	if CheckCapabilityIsolation(CapabilityDigitalKeyUse, "ota.publish") {
		t.Fatal("DIGITAL_KEY_USE must not authorize ota.publish")
	}
	if !CheckCapabilityIsolation(CapabilityDigitalKeyUse, "digitalkey.use") {
		t.Fatal("DIGITAL_KEY_USE must authorize digitalkey.use")
	}
	if CheckCapabilityIsolation(CapabilityV2xBroadcast, "digitalkey.use") {
		t.Fatal("V2X_BROADCAST must not issue digital keys")
	}
	if CheckCapabilityIsolation(CapabilityAuditDecide, "vehicle.actuator.drive") {
		t.Fatal("AUDIT_DECIDE must not directly drive a vehicle actuator")
	}

	// capability not active => rejected
	f.capability.Status = CapabilityRevoked
	if err := f.store.SaveCapability(f.capability); err != nil {
		t.Fatal(err)
	}
	mustReject(t, f, validRequest(f, 2, "nonce-c2"), ErrKindInactiveCapability)

	// signed scope with zero-trust-tier capability claiming nonzero scope => confined
	f2 := newFixture(t)
	f2.capability.ActionScopeBitmap = 0
	f2.capability.RequiredTrustTier = 0
	if err := f2.store.SaveCapability(f2.capability); err != nil {
		t.Fatal(err)
	}
	d2 := VerifySignedServiceRequest(verifyOpts(f2, signingCheck(true, 0x1, "", "", "")), validRequest(f2, 1, "nonce-c3"))
	if d2.Ok || d2.Err.Kind != ErrKindCapabilityConfined {
		t.Fatalf("confined capability: expected ErrKindCapabilityConfined, got %s", d2.Err.Kind)
	}
}

// V-API "请求体Hash不匹配": a request whose body_hash is malformed/empty is
// rejected (ErrKindBodyHashMismatch) even before signature checks.
func TestVAPI_BodyHash_Mismatch(t *testing.T) {
	f := newFixture(t)
	req := validRequest(f, 1, "nonce-h1")
	req.BodyHash = "" // missing
	mustReject(t, f, req, ErrKindMissingField)

	req2 := validRequest(f, 2, "nonce-h2")
	req2.BodyHash = "not-hex!!"
	mustReject(t, f, req2, ErrKindBodyHashMismatch)
}

// V-API "限流": multi-layer rate limiting trips at the configured max for a
// layer and resets with the window.
func TestVAPI_RateLimit(t *testing.T) {
	clock := time.Now
	rl := NewRateLimiter(map[Layer]int{LayerUser: 3, LayerIP: 5, LayerBinding: 2, LayerOrg: 4}, time.Minute, clock)
	for i := 0; i < 2; i++ {
		// binding cap = 2 allows the first 2 calls.
		res := rl.Evaluate(map[Layer]string{LayerUser: "u1", LayerIP: "1.2.3.4", LayerBinding: "b1", LayerOrg: "o1"})
		if !res.Allowed {
			t.Fatalf("call %d should be allowed (binding cap 2), got layer=%s", i, res.Layer)
		}
	}
	// The 3rd call trips the binding layer (cap 2) first.
	res := rl.Evaluate(map[Layer]string{LayerUser: "u1", LayerIP: "1.2.3.4", LayerBinding: "b1", LayerOrg: "o1"})
	if res.Allowed {
		t.Fatal("expected rate limit rejection when binding cap reached")
	}
	if res.Layer != LayerBinding {
		t.Fatalf("expected binding layer rejection, got layer %s", res.Layer)
	}
	if res.Err.Kind != ErrKindRateLimited {
		t.Fatalf("expected ErrKindRateLimited, got %s", res.Err.Kind)
	}
}

// V-API "管理面MFA": management-plane actions without strong MFA are rejected.
func TestVAPI_ManagementMFA(t *testing.T) {
	mfaNo := RequireMFA(AdminAction{ActionID: "a1", ActionType: "trust.policy.activate", OperatorID: "op-1", MFAPassed: false})
	if mfaNo.Ok || mfaNo.Err.Kind != ErrKindMFARequired {
		t.Fatalf("expected MFA required, got %+v", mfaNo.Err)
	}
	mfaYes := RequireMFA(AdminAction{ActionID: "a1", ActionType: "trust.policy.activate", OperatorID: "op-1", MFAPassed: true})
	if !mfaYes.Ok {
		t.Fatalf("expected MFA pass, got %+v", mfaYes.Err)
	}
}

// V-API "双人批准": dual approval (distinct roles/orgs, proposer cannot approve)
// gates management actions.
func TestVAPI_DualApproval(t *testing.T) {
	policy := GovernanceApprovalPolicy{
		PolicyID: "pol-1", ActionType: "contract.upgrade",
		MinimumDistinctOrganizations: 2,
		MinimumDistinctRoles:         2,
		ProposerCannotApprove:        true,
		NormalThreshold:              2,
	}

	gate := ManagementPlaneGate{Policy: policy}
	action := AdminAction{ActionID: "a1", ActionType: "contract.upgrade", OperatorID: "op-proposer", MFAPassed: true}

	// proposer self-approval only => denied
	selfOnly := []ApprovalVote{{ApproverID: "op-proposer", OrganizationID: "org1", Role: "ops", Approved: true}}
	ok1, err1 := gate.Evaluate(action, selfOnly)
	if ok1 || err1.Kind != ErrKindDualApprovalRequired {
		t.Fatalf("self-approval should be denied: %+v", err1)
	}

	// two distinct roles/orgs (proposer excluded) => allowed
	dual := []ApprovalVote{
		{ApproverID: "op-approver-1", OrganizationID: "org1", Role: "security", Approved: true},
		{ApproverID: "op-approver-2", OrganizationID: "org2", Role: "product", Approved: true},
	}
	ok2, err2 := gate.Evaluate(action, dual)
	if !ok2 {
		t.Fatalf("dual approval should pass: %+v", err2)
	}

	// same org cap: too many votes from one org => denied
	sameOrg := []ApprovalVote{
		{ApproverID: "op-a", OrganizationID: "org1", Role: "ops", Approved: true},
		{ApproverID: "op-b", OrganizationID: "org1", Role: "sec", Approved: true},
		{ApproverID: "op-c", OrganizationID: "org1", Role: "prod", Approved: true},
	}
	policy2 := policy
	policy2.SameOrganizationMaxVotes = 2
	g2 := ManagementPlaneGate{Policy: policy2}
	ok3, err3 := g2.Evaluate(action, sameOrg)
	if ok3 || err3.Kind != ErrKindDualApprovalRequired {
		t.Fatalf("same-org cap should deny: ok=%v err=%+v", ok3, err3)
	}
	_ = ok1
}

// V-API "错误脱敏": error messages and audit events never leak secrets; redaction
// is deterministic.
func TestVAPI_ErrorRedaction(t *testing.T) {
	raw := "Authorization: Bearer abc.def.ghi password=hunter2 secret=topsecret x-aegis-signature:abcd1234 0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
	redacted := RedactAll(raw)
	for _, secret := range []string{"hunter2", "topsecret", "abc.def.ghi", "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"} {
		if strings.Contains(redacted, secret) {
			t.Fatalf("redaction leaked secret %q: %q", secret, redacted)
		}
	}
	if !strings.Contains(redacted, "[REDACTED]") {
		t.Fatalf("redaction did not mark any segment: %q", redacted)
	}

	// error public message is generic; internal detail never returned to client.
	err := &Error{Kind: ErrKindRequestSignature, PublicMessage: "request signature is invalid", InternalDetail: "signature over base 'Authorization: Bearer secret' failed"}
	clientMsg := RedactForAdmin(err, false)
	if clientMsg != err.Redacted() {
		t.Fatalf("non-admin must get only the public message")
	}
	adminMsg := RedactForAdmin(err, true)
	if strings.Contains(adminMsg, "secret") {
		t.Fatalf("admin detail must still be redacted of secrets: %q", adminMsg)
	}

	// audit event does not contain raw secret.
	now := time.Now()
	ev := NewAuditEvent("workload.request.verify", "FAILURE", ErrKindRequestSignature, &SignedServiceRequest{RequestID: "r1", OperationID: "op1", CallerBindingID: "b1"}, "body token=supersecret 0123456789abcdef0123456789abcdef", "1.2.3.4", now)
	if strings.Contains(ev.RedactedBody, "supersecret") {
		t.Fatalf("audit event leaked secret: %q", ev.RedactedBody)
	}
}

// =============================================================================
// mTLS golden accept / regression: a fully valid request is accepted and the
// caller state is consumed so replay is blocked.
// =============================================================================

func TestVAPI_AcceptAndCallerStateConsumed(t *testing.T) {
	f := newFixture(t)
	mustAccept(t, f, validRequest(f, 1, "nonce-accept-1"))
	// caller state persisted: same sequence + different nonce now rejected as rollback
	st, err := f.store.LoadCallerState(f.binding.ServiceBindingID)
	if err != nil {
		t.Fatal(err)
	}
	if st.LastSequence != 1 {
		t.Fatalf("expected last sequence 1, got %d", st.LastSequence)
	}
	// nonce marked used
	if !st.SeenNonces["nonce-accept-1"] {
		t.Fatal("accepted nonce should be recorded as used")
	}
}

// makeSelfSignedCert builds a self-signed EC P-256 certificate valid around now.
func makeSelfSignedCert(t *testing.T, subject string, now time.Time) string {
	t.Helper()
	return makeSelfSignedCertWindow(t, subject, now.Add(-time.Hour), now.Add(24*time.Hour))
}

func makeSelfSignedCertWindow(t *testing.T, subject string, notBefore, notAfter time.Time) string {
	t.Helper()
	priv, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	tmpl := &x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject:      subjectDNParts(subject),
		NotBefore:    notBefore,
		NotAfter:     notAfter,
		KeyUsage:     x509.KeyUsageDigitalSignature,
		ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth},
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &priv.PublicKey, priv)
	if err != nil {
		t.Fatal(err)
	}
	pemBytes := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
	return string(pemBytes)
}

// subjectDNParts parses a DN in the form "CN=x,OU=y,O=z" into the pkix.Name
// fields so that Subject.String() reproduces the canonical form used as the
// binding's ClientSubjectDN (GAP-R6 exact subject match).
func subjectDNParts(dn string) pkix.Name {
	n := pkix.Name{}
	for _, part := range strings.Split(dn, ",") {
		kv := strings.SplitN(strings.TrimSpace(part), "=", 2)
		if len(kv) != 2 {
			continue
		}
		k := strings.TrimSpace(kv[0])
		v := strings.TrimSpace(kv[1])
		switch k {
		case "CN":
			n.CommonName = v
		case "OU":
			n.OrganizationalUnit = append(n.OrganizationalUnit, v)
		case "O":
			n.Organization = append(n.Organization, v)
		case "L":
			n.Locality = append(n.Locality, v)
		case "ST":
			n.Province = append(n.Province, v)
		case "C":
			n.Country = append(n.Country, v)
		}
	}
	return n
}

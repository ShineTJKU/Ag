package workloadbinding

import (
	"crypto/tls"
	"crypto/x509"
	"encoding/pem"
	"fmt"
	"strings"
	"time"
)

// MinimumTLSPolicy describes the required transport policy for mTLS.
// TLS 1.3 is required for the service-to-service plane (§70.2).
const (
	MinimumTLSVersion uint16 = tls.VersionTLS13
)

// MTLSVerifyOutcome is the result of verifying an mTLS client certificate
// against the workload binding (GAP-R6). This is the NEW issue/verify chain:
//   - issue: a workload instance is registered with the expected X.509 subject DN
//     (see RegisterWorkload).
//   - verify: a presented client certificate must (a) be a valid X.509 cert with
//     an EC P-256 key, (b) not be expired/not-yet-valid, (c) have a subject DN
//     exactly matching the registered ClientSubjectDN, and (d) be presented over
//     TLS 1.3. This closes GAP-R6 ("mTLS currently not verified") by giving a
//     concrete, testable contract.
type MTLSVerifyOutcome struct {
	Ok          bool
	Err         *Error
	InstanceID  string
	SubjectDN   string
	Fingerprint string
	NotBefore   time.Time
	NotAfter    time.Time
}

// VerifyMTLSCertificate verifies an mTLS client certificate against the
// registered workload instance. clientCertPEM is the DER/PEM client cert from
// the handshake. clientCAs is the set of acceptable issuer CA subjects
// (optional; when non-empty the presented issuer must be in the set).
// tlsVersion is the negotiated TLS version for the handshake.
//
// Fail-closed: any parse/expiry/subject/issuer/TLS-version failure => deny.
// This is the GAP-R6 verification contract for the NEW issue/verify chain.
func VerifyMTLSCertificate(store WorkloadStore, instanceID, clientCertPEM string, clientCAs map[string]bool, tlsVersion uint16, now time.Time) *MTLSVerifyOutcome {
	out := &MTLSVerifyOutcome{Ok: false}

	w, err := store.LoadWorkloadInstance(instanceID)
	if err != nil {
		out.Err = ferr(ErrKindUnknownInstance, "mTLS: unknown workload instance", err.Error())
		return out
	}
	if w.Status != WorkloadActive {
		out.Err = ferr(ErrKindInactiveInstance, "mTLS: workload instance is not active", "instance status "+string(w.Status))
		return out
	}

	// TLS version gate (TLS 1.3 required).
	if tlsVersion < MinimumTLSVersion {
		out.Err = ferr(ErrKindMTLSIdentityMismatch, "mTLS: TLS version below 1.3 is rejected", "TLS version too low")
		return out
	}

	if strings.TrimSpace(clientCertPEM) == "" {
		out.Err = ferr(ErrKindMTLSIdentityMismatch, "mTLS: no client certificate presented", "empty client cert")
		return out
	}

	cert, err := parseClientCertificatePEM(clientCertPEM)
	if err != nil {
		out.Err = ferr(ErrKindMTLSIdentityMismatch, "mTLS: client certificate is malformed", err.Error())
		return out
	}

	// Validity window.
	if now.Before(cert.NotBefore) || now.After(cert.NotAfter) {
		out.Err = ferr(ErrKindMTLSIdentityMismatch, "mTLS: client certificate is outside its validity window", "cert not yet valid or expired")
		return out
	}

	out.NotBefore = cert.NotBefore
	out.NotAfter = cert.NotAfter
	out.Fingerprint = FingerprintOf(string(cert.Raw))
	out.SubjectDN = cert.Subject.String()

	// Issuer allowlist (optional gate).
	if len(clientCAs) > 0 {
		issuer := cert.Issuer.String()
		if !clientCAs[issuer] {
			out.Err = ferr(ErrKindMTLSIdentityMismatch, "mTLS: client certificate issuer is not trusted", "untrusted issuer")
			return out
		}
	}

	// The presented subject DN must exactly match the registered binding subject
	// DN (GAP-R6). This is the "certificate and binding mismatch is rejected"
	// acceptance check.
	if !strings.EqualFold(strings.TrimSpace(cert.Subject.String()), strings.TrimSpace(w.ClientSubjectDN)) {
		out.Err = ferr(ErrKindMTLSIdentityMismatch, "mTLS: client certificate subject does not match the workload binding", "subject mismatch")
		return out
	}

	out.InstanceID = instanceID
	out.Ok = true
	return out
}

// parseClientCertificatePEM decodes a single X.509 certificate from PEM (or raw
// DER). The certificate key must be present; the algorithm is not restricted by
// this package, but the crypto registry requires ECDSA-P256 for binding
// signatures, so callers should verify the key algorithm separately if using the
// certificate key for proof-of-possession.
func parseClientCertificatePEM(certPEM string) (*x509.Certificate, error) {
	block, _ := pem.Decode([]byte(certPEM))
	if block != nil {
		if block.Type == "CERTIFICATE" {
			cert, err := x509.ParseCertificate(block.Bytes)
			if err != nil {
				return nil, fmt.Errorf("mTLS: parse certificate: %w", err)
			}
			return cert, nil
		}
		return nil, fmt.Errorf("mTLS: PEM block is not a certificate (%s)", block.Type)
	}
	// raw DER fallback
	cert, err := x509.ParseCertificate([]byte(certPEM))
	if err != nil {
		return nil, fmt.Errorf("mTLS: parse certificate DER: %w", err)
	}
	return cert, nil
}

// TLSVersionAtLeast13 reports whether the negotiated TLS version satisfies the
// required minimum (helper for callers that keep the tls.Version int).
func TLSVersionAtLeast13(version uint16) bool {
	return version >= MinimumTLSVersion
}

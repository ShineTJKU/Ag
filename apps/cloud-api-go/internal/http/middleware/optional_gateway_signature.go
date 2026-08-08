// OptionalGatewaySignature provides a proof-of-possession gate that is
// enforcement-optional on the REQUEST side but never weakens the boundary on
// the RESPONSE side.
//
// Security rationale (FIX-V292-SEC-01 / NEW-GAP-D, A8 governance): the
// gateway profile read route (GET /gateways/{id}/profile) is consumed by the
// deployed C++ gateway with a plain, unauthenticated GET that carries no
// X-Aegis-* signature headers. Hard-requiring a mandatory GatewaySignature on
// that route would break the legitimate production gateway bootstrap before
// it can even fetch its identity/binding metadata. Instead the route is
// wrapped by OptionalGatewaySignature:
//
//   - NO signature headers presented       -> pass through UNAUTHENTICATED.
//     The downstream handler MUST NOT return authorization material for an
//     unauthenticated caller (it returns minimal non-sensitive metadata).
//   - Some / partial signature headers are presented -> the FULL mandatory
//     GatewaySignature verification runs. A missing/extra header, stale
//     timestamp, unknown gateway, revoked/expired/non-VERIFIED identity, key
//     mismatch, invalid signature, nonce replay, or high-S malleation is
//     rejected with HTTP 401 (fail-closed) and recorded to the audit log.
//
// On success the verified identity is stored in the request context (same key
// as GatewaySignature) so downstream handlers can distinguish an authenticated
// proof-of-possession caller and authorize read of the full profile. This
// file deliberately reuses the frozen, tested mandatory middleware instead of
// duplicating the ECDSA/lifecycle/nonce verification logic.
package middleware

import (
	"database/sql"
	"net/http"
)

// hasAnySignatureHeader reports whether the request presented at least one
// gateway request-signature header. The presence of any one is treated as an
// intent to authenticate: the mandatory GatewaySignature middleware then
// enforces that ALL required headers are present and the signature verifies.
func hasAnySignatureHeader(r *http.Request) bool {
	return r.Header.Get(HeaderVehicleID) != "" ||
		r.Header.Get(HeaderGatewayID) != "" ||
		r.Header.Get(HeaderIdentityID) != "" ||
		r.Header.Get(HeaderTimestamp) != "" ||
		r.Header.Get(HeaderNonce) != "" ||
		r.Header.Get(HeaderSignature) != "" ||
		r.Header.Get(HeaderSignatureAlgorithm) != ""
}

// OptionalGatewaySignature returns a middleware that applies proof-of-
// possession verification only when the caller presents any X-Aegis-*
// signature header. When no signature headers are present the request is
// passed through unauthenticated (the handler decides how much to disclose);
// when any signature header is present the mandatory GatewaySignature
// verification is applied verbatim so an incomplete/invalid signature is
// rejected with HTTP 401 and never downgraded to a partial read.
func OptionalGatewaySignature(db *sql.DB) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if !hasAnySignatureHeader(r) {
				next.ServeHTTP(w, r)
				return
			}
			GatewaySignature(db)(next).ServeHTTP(w, r)
		})
	}
}

// Package protocol implements the AegisDrive Protocol Contract v1 shared
// primitives used across Go services (cloud-api-go and cloud-workers-go).
//
// These helpers are the authoritative Go implementation of the contract
// defined in docs/architecture/aegisdrive_protocol_contract_v1.md. C++
// Gateway mirrors them in apps/gateway-cpp/{include,src}/protocol/. Qt does
// NOT implement protocol primitives — it only displays fields returned by
// the Gateway / Cloud API.
//
// Covered primitives:
//   - CanonicalJSON  (RFC 8785 JCS subset: sorted keys, no whitespace)
//   - Fingerprint     (standard SPKI-DER + legacy AEGIS-ECDH-P256-SEC1)
//   - Signature       (AEGIS-SIGN-V1 signing base + body hash)
//   - EvidenceHash    (payload_hash / event_hash / merkle_root)
//   - Errors          (canonical error code constants)
//   - States          (Evidence / OTA / V2X / Digital Key / Command states)
package protocol

import (
	"bytes"
	"encoding/json"
	"fmt"
	"sort"
)

// Protocol version constants — see aegisdrive_protocol_contract_v1.md §1.
const (
	ProtocolVersion       = "AEGIS-PROTOCOL-V1"
	SignatureVersion      = "AEGIS-SIGN-V1"
	EvidenceVersion       = "AEGIS-EVIDENCE-V1"
	OTAVersion            = "AEGIS-OTA-V1"
	V2XTrustVersion       = "AEGIS-V2X-TRUST-V1"
	DigitalKeyVersion     = "AEGIS-DIGITAL-KEY-V1"
	SignatureAlgorithmECDSA = "ECDSA-P256-SHA256"
)

// CanonicalJSON serializes v into canonical JSON bytes following the
// AegisDrive Protocol Contract v1 §4 rules (RFC 8785 JCS subset):
//
//   - object keys sorted by Unicode codepoint ascending
//   - no insignificant whitespace
//   - UTF-8
//
// The default json.Marshal output is NOT canonical because Go marshals
// map[string]interface{} in random key order. This function re-marshals
// through a sorted traversal so the output is deterministic and matches
// the C++ aegisdrive::CanonicalJSON implementation byte-for-byte.
//
// Hash inputs for signing and evidence MUST pass through this function.
func CanonicalJSON(v interface{}) ([]byte, error) {
	// First marshal to decode into a generic tree.
	raw, err := json.Marshal(v)
	if err != nil {
		return nil, fmt.Errorf("canonical json: marshal: %w", err)
	}
	var node interface{}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	if err := dec.Decode(&node); err != nil {
		return nil, fmt.Errorf("canonical json: decode: %w", err)
	}
	var buf bytes.Buffer
	if err := writeCanonical(&buf, node); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// writeCanonical walks the decoded JSON tree and emits canonical bytes.
func writeCanonical(buf *bytes.Buffer, node interface{}) error {
	switch v := node.(type) {
	case nil:
		buf.WriteString("null")
	case bool:
		if v {
			buf.WriteString("true")
		} else {
			buf.WriteString("false")
		}
	case json.Number:
		buf.WriteString(string(v))
	case float64:
		// json.Number path above handles most numeric cases; this is a fallback.
		buf.WriteString(jsonNumber(v))
	case int:
		buf.WriteString(fmt.Sprintf("%d", v))
	case int64:
		buf.WriteString(fmt.Sprintf("%d", v))
	case string:
		writeJSONString(buf, v)
	case []interface{}:
		buf.WriteByte('[')
		for i, item := range v {
			if i > 0 {
				buf.WriteByte(',')
			}
			if err := writeCanonical(buf, item); err != nil {
				return err
			}
		}
		buf.WriteByte(']')
	case map[string]interface{}:
		keys := make([]string, 0, len(v))
		for k := range v {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		buf.WriteByte('{')
		for i, k := range keys {
			if i > 0 {
				buf.WriteByte(',')
			}
			writeJSONString(buf, k)
			buf.WriteByte(':')
			if err := writeCanonical(buf, v[k]); err != nil {
				return err
			}
		}
		buf.WriteByte('}')
	default:
		return fmt.Errorf("canonical json: unsupported type %T", node)
	}
	return nil
}

// writeJSONString emits a JSON-escaped string. We use json.Marshal for the
// string alone to get standard escaping, then strip the surrounding quotes
// is unnecessary — we keep them. This guarantees UTF-8 + standard escapes.
func writeJSONString(buf *bytes.Buffer, s string) {
	b, _ := json.Marshal(s)
	buf.Write(b)
}

// jsonNumber formats a float64 as minimal JSON number.
func jsonNumber(f float64) string {
	// json.Marshal already produces minimal number representation.
	b, _ := json.Marshal(f)
	return string(b)
}

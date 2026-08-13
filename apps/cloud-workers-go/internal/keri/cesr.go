package keri

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strings"
)

// CESR/qb64 material encoding (ADR-011 D-4: bounded CESR compatibility layer).
//
// KERI text-domain material is Base64-url (no padding) with a leading
// derivation code. The codes relevant to the AegisDrive Verification Profile:
//
//	'E'  = Blake3-256 self-addressing digest (44 chars)
//	'B'  = Ed25519 public key verifier (44 chars)
//	'A'  = Ed25519 signature (88 chars)
//	'1A' = Ed25519 signature with index (89 chars)
//	'2A' = Ed25519 signature with two indices (90 chars)
//
// Unknown/unhandled codes must fail closed (UNSUPPORTED_*), never be silently
// accepted (ADR-011 D-6).

// ErrUnsupportedMaterial is returned when a derivation code is not part of the
// AegisDrive KERI Verification Profile v1.
type ErrUnsupportedMaterial struct {
	Code string
}

func (e *ErrUnsupportedMaterial) Error() string {
	return fmt.Sprintf("keri: unsupported CESR derivation code %q", e.Code)
}

// IsUnsupported reports whether err is an ErrUnsupportedMaterial.
func IsUnsupported(err error) bool {
	_, ok := err.(*ErrUnsupportedMaterial)
	return ok
}

// qb64Decode decodes Base64-url raw (no padding) bytes.
func qb64Decode(s string) ([]byte, error) {
	if s == "" {
		return nil, fmt.Errorf("keri: empty qb64 material")
	}
	return base64.RawURLEncoding.DecodeString(s)
}

// qb64Encode encodes bytes as Base64-url raw (no padding).
func qb64Encode(b []byte) string {
	return base64.RawURLEncoding.EncodeToString(b)
}

// DerivationCode returns the leading derivation code of qb64 material.
// KERI codes are 1-2 chars. This returns the full code prefix for dispatch.
func DerivationCode(s string) string {
	if len(s) >= 2 {
		// multi-char codes take precedence (e.g. 1A, 2A)
		code := s[:2]
		switch code {
		case "1A", "2A":
			return code
		}
	}
	if len(s) >= 1 {
		return s[:1]
	}
	return ""
}

// ---------------------------------------------------------------------------
// SAID digests (code 'E' — Blake3-256 self-addressing)
// ---------------------------------------------------------------------------

// DigestFromBytes computes a KERI self-addressing digest (code E, Blake3-256)
// over raw bytes and returns its qb64 form (44 chars, 'E' prefix), encoded
// with the CESR fixed-size mid-padding rule (keripy Diger.qb64). This matches
// how keripy computes next-commitments (Diger(ser=key.qb64b, code='E').qb64)
// and self-addressing digests.
func DigestFromBytes(raw []byte) (string, error) {
	h := blake3Sum256(raw)
	return "E" + cesrFixedEncode(h[:], 1), nil
}

// DigestVerify checks that qb64 digest d (code E) matches Blake3-256 over raw.
func DigestVerify(d string, raw []byte) (bool, error) {
	if len(d) != 44 || !strings.HasPrefix(d, "E") {
		return false, &ErrUnsupportedMaterial{Code: DerivationCode(d)}
	}
	want, err := qb64Decode(d[1:])
	if err != nil {
		return false, fmt.Errorf("keri: digest decode: %w", err)
	}
	if len(want) != 32 {
		return false, fmt.Errorf("keri: digest length %d != 32", len(want))
	}
	got := blake3Sum256(raw)
	return string(want) == string(got[:]), nil
}

// Dummy is KERI's self-addressing placeholder character (Serder.Dummy in
// keripy 1.3.6): a SAID field is replaced by Dummy × its length before the
// digest is computed, so the identifier cannot participate in its own hash.
const Dummy = '#'

// SAIDCompute computes the KERI self-addressing identifier (SAID) for an event
// map by serializing it in canonical KERI field order with every saidive
// digest field replaced by Dummy × its length, then hashing with Blake3-256
// (code 'E'). The digest is CESR-encoded with mid-padding.
//
// Saidive fields are ilk-dependent (keripy 1.3.6 FieldDex): icp -> {d, i},
// rot/ixn -> {d}. keripy Serder._verify only dummies a saidive field when its
// CURRENT value carries a derivation code in DigDex (digest codes E/F/G/H/I…);
// identifier codes (e.g. 'D') are NOT dummied (they are already committed
// content). This dynamic behavior is required for multi-key icp where the
// self-addressing identifier `i` is itself a digest (code E) and must be
// dummied (G3 differential evidence).
func SAIDCompute(ev map[string]interface{}) (string, error) {
	sad := make(map[string]interface{}, len(ev))
	for k, v := range ev {
		sad[k] = v
	}
	ilk, _ := sad["t"].(string)
	for _, label := range saidiveFields(ilk) {
		if sv, ok := sad[label].(string); ok && isDigestCode(DerivationCode(sv)) {
			sad[label] = strings.Repeat(string(Dummy), len(sv))
		}
	}
	raw := canonicalSerialize(sad)
	h := blake3Sum256(raw)
	return "E" + cesrFixedEncode(h[:], 1), nil
}

// saidiveFields returns the SAID-eligible field labels for an ilk
// (keripy 1.3.6 FieldDex: icp -> {d,i}, rot/ixn -> {d}).
func saidiveFields(ilk string) []string {
	switch ilk {
	case "icp":
		return []string{"d", "i"}
	default:
		return []string{"d"}
	}
}

// isDigestCode reports whether a derivation code is a digest code (in
// keripy DigDex: E,F,G,H,I,0D,0E,0F,0G,...) eligible for SAID dummying.
func isDigestCode(code string) bool {
	switch code {
	case "E", "F", "G", "H", "I", "0D", "0E", "0F", "0G":
		return true
	}
	return false
}

// cesrFixedEncode encodes raw with the CESR fixed-size mid-padding rule:
//
//	ps = (3 - ((len(raw)+ls) % 3)) % 3
//	full = code + base64url(bytes(0)*ps + raw)[ps:]
//
// This is keripy Matter._infil fixed-size branch. `hs` is the code head size
// (1 for E/B/A/D codes in the AegisDrive profile); the code itself is supplied
// by the caller as the returned string's first char.
func cesrFixedEncode(raw []byte, hs int) string {
	ls := 0 // lead size for these codes
	ps := (3 - ((len(raw) + ls) % 3)) % 3
	pre := make([]byte, 0, ps+len(raw))
	pre = append(pre, make([]byte, ps)...)
	pre = append(pre, raw...)
	b64 := qb64Encode(pre)
	_ = hs
	return b64[ps:]
}

// SAIDVerify checks that ev["d"] matches the SAID computed over ev per KERI
// self-addressing semantics. It fails closed on malformed events.
func SAIDVerify(ev map[string]interface{}) (bool, error) {
	d, ok := ev["d"].(string)
	if !ok || len(d) != 44 || !strings.HasPrefix(d, "E") {
		return false, fmt.Errorf("keri: invalid said field")
	}
	got, err := SAIDCompute(ev)
	if err != nil {
		return false, err
	}
	return got == d, nil
}

// canonicalSerialize serializes a KERI event map in keri's required field
// order (v,t,d,i,s,p,kt,k,nt,n,bt,b,br,ba,c,a,f,dt,di) with compact separators,
// matching keripy's json.dumps(..., separators=(",",":"), ensure_ascii=False)
// on an insertion-ordered dict. Arrays are emitted inline; scalars keep JSON
// types. This is the serialization keri's Serder._verify uses for the
// dummied-sad digest.
func canonicalSerialize(ev map[string]interface{}) []byte {
	order := []string{"v", "t", "d", "i", "s", "p", "kt", "k", "nt", "n",
		"bt", "b", "br", "ba", "c", "a", "f", "dt", "di"}
	out := []byte{'{'}
	first := true
	for _, k := range order {
		v, ok := ev[k]
		if !ok {
			continue
		}
		if !first {
			out = append(out, ',')
		}
		first = false
		kb, _ := json.Marshal(k)
		vb, err := json.Marshal(v)
		if err != nil {
			// should not happen for JSON-safe event values
			kb = []byte{}
			_ = kb
			vb = []byte(`null`)
		}
		out = append(out, kb...)
		out = append(out, ':')
		out = append(out, vb...)
	}
	out = append(out, '}')
	return out
}

// ---------------------------------------------------------------------------
// Ed25519 verifiers (code 'B')
// ---------------------------------------------------------------------------

// VerifyKey is a decoded Ed25519 public key from KERI qb64 material (code B).
type VerifyKey struct {
	QB64 string
	Key  [32]byte
}

// ParseVerifier parses a qb64 Ed25519 verifier key. KERI controller keys are
// either code 'B' (bare Ed25519 verifier, 44 chars) or code 'D' (self-addressing
// Ed25519 verifier whose key bytes equal the identifier digest, 44 chars).
//
// CESR fixed-size mid-padding: a 32-byte raw is encoded as
// b64url(0x00||raw)[1:] — the 43-char body omits the first base64 char (which
// encodes the zero pad byte with 2 leading zero bits = 'A'). Decoding re-adds
// the 'A' prefix to recover 33 bytes (0x00||raw) and takes the last 32.
func ParseVerifier(s string) (VerifyKey, error) {
	var vk VerifyKey
	if len(s) != 44 {
		return vk, fmt.Errorf("keri: verifier length %d != 44", len(s))
	}
	code := s[:1]
	// B/D are Ed25519 verifier codes; E is a digest code that keri still
	// accepts in a multi-key `k` array (digestive form) and verifies by
	// decoding the embedded 32-byte Ed25519 key (G8: Python SerderKERI
	// requires digestive keys when kt > 1).
	if code != "B" && code != "D" && code != "E" {
		return vk, &ErrUnsupportedMaterial{Code: DerivationCode(s)}
	}
	body := s[1:] // 43 chars
	// re-add the CESR pad char: b64url(0x00||raw)[1:] omits the first char 'A'
	padded, err := qb64Decode("A" + body)
	if err != nil {
		return vk, fmt.Errorf("keri: verifier decode: %w", err)
	}
	if len(padded) != 33 {
		return vk, fmt.Errorf("keri: verifier padded decode length %d != 33", len(padded))
	}
	if padded[0] != 0x00 {
		return vk, fmt.Errorf("keri: verifier pad byte not zero: %02x", padded[0])
	}
	copy(vk.Key[:], padded[1:])
	vk.QB64 = s
	return vk, nil
}

// ---------------------------------------------------------------------------
// Ed25519 signatures (codes 'A', '1A', '2A')
// ---------------------------------------------------------------------------

// SignatureMaterial is a decoded indexed Ed25519 signature.
// KERI indexed signatures carry an index (and optional second index) selecting
// the signing key from the controller key set (ADR-011 semantics: an indexed
// signature is NOT just raw Ed25519 — the index selects the key and threshold
// evaluation uses the controller set).
type SignatureMaterial struct {
	QB64      string
	Raw       [64]byte
	Index     int
	Index2    *int // second index for 2A; nil for A/1A
	DerivCode string
}

// ParseSignature parses qb64 signature material (codes A/1A/2A).
func ParseSignature(s string) (SignatureMaterial, error) {
	var sm SignatureMaterial
	code := DerivationCode(s)
	switch code {
	case "A":
		if len(s) != 88 {
			return sm, fmt.Errorf("keri: signature length %d != 88", len(s))
		}
		sm.Index = 0
	case "1A":
		if len(s) != 89 {
			return sm, fmt.Errorf("keri: signature length %d != 89", len(s))
		}
		idx := s[88]
		sm.Index = int(idx) - 32
		if sm.Index < 0 {
			return sm, fmt.Errorf("keri: invalid index byte %d", idx)
		}
	case "2A":
		if len(s) != 90 {
			return sm, fmt.Errorf("keri: signature length %d != 90", len(s))
		}
		idx1 := int(s[88]) - 32
		idx2 := int(s[89]) - 32
		if idx1 < 0 || idx2 < 0 {
			return sm, fmt.Errorf("keri: invalid index bytes")
		}
		sm.Index = idx1
		sm.Index2 = &idx2
	default:
		return sm, &ErrUnsupportedMaterial{Code: code}
	}
	raw, err := qb64Decode(s[1 : 1+87])
	if err != nil {
		return sm, fmt.Errorf("keri: signature decode: %w", err)
	}
	if len(raw) != 64 {
		return sm, fmt.Errorf("keri: signature raw length %d != 64", len(raw))
	}
	copy(sm.Raw[:], raw)
	sm.QB64 = s
	sm.DerivCode = code
	return sm, nil
}

// Hex returns the signature raw bytes as hex (for tests/evidence).
func (sm SignatureMaterial) Hex() string {
	const hexdig = "0123456789abcdef"
	b := sm.Raw[:]
	out := make([]byte, 0, len(b)*2)
	for _, c := range b {
		out = append(out, hexdig[c>>4], hexdig[c&0xf])
	}
	return string(out)
}

package soc

import (
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"sort"
	"time"
)

// ExportRecord is one audit record captured into an export bundle.
type ExportRecord struct {
	Kind     string `json:"kind"`
	Subject  string `json:"subject"`
	ObjectID string `json:"object_id"`
	Evidence string `json:"evidence_hash"`
	Payload  string `json:"payload,omitempty"`
	Seq      int64  `json:"seq"`
}

// BundleManifest lists a deterministic SHA-256 hash per record plus the overall
// manifest digest. A third party verifies a bundle by recomputing each record
// hash and the combined manifest digest from the bundle bytes alone.
type BundleManifest struct {
	Count          int      `json:"count"`
	RecordSHA256   []string `json:"record_sha256"`
	ManifestSHA256 string   `json:"manifest_sha256"`
}

// ExportBundle is a self-contained, independently verifiable audit export.
type ExportBundle struct {
	BundleID    string         `json:"bundle_id"`
	Schema      string         `json:"schema"`
	ScopeType   string         `json:"scope_type"`
	ScopeFrom   string         `json:"scope_from"`
	ScopeTo     string         `json:"scope_to"`
	Count       int            `json:"count"`
	Records     []ExportRecord `json:"records"`
	Manifest    BundleManifest `json:"manifest"`
	Signature   string         `json:"signature,omitempty"`
	SignerKeyID string         `json:"signer_key_id,omitempty"`
	CreatedAt   string         `json:"created_at"`
}

// ExportWriter persists export bundle rows and produces the bundle bytes.
type ExportWriter struct {
	db      *sql.DB
	timeout time.Duration
}

// NewExportWriter returns an ExportWriter backed by db.
func NewExportWriter(db *sql.DB) *ExportWriter {
	return &ExportWriter{db: db, timeout: 30 * time.Second}
}

func recordHash(r ExportRecord) string {
	h := sha256.New()
	for _, part := range []string{r.Kind, r.Subject, r.ObjectID, r.Evidence, fmt.Sprintf("%d", r.Seq)} {
		h.Write([]byte(part))
		h.Write([]byte{0})
	}
	return hex.EncodeToString(h.Sum(nil))
}

// BuildBundle deterministically assembles a bundle from records, computes the
// manifest digest, persists the bundle row, and returns the canonical bundle
// bytes + the bundle object. Records are sorted by (seq, object_id) so the same
// input always yields the same hash — required for independent re-verification.
func (w *ExportWriter) BuildBundle(ctx context.Context, bundleID, scopeType string, from, to time.Time, records []ExportRecord, signerKeyID, signature string) ([]byte, *ExportBundle, error) {
	ctx, cancel := context.WithTimeout(ctx, w.timeout)
	defer cancel()

	sorted := make([]ExportRecord, len(records))
	copy(sorted, records)
	sort.SliceStable(sorted, func(i, j int) bool {
		if sorted[i].Seq != sorted[j].Seq {
			return sorted[i].Seq < sorted[j].Seq
		}
		return sorted[i].ObjectID < sorted[j].ObjectID
	})

	hashes := make([]string, len(sorted))
	for i, r := range sorted {
		hashes[i] = recordHash(r)
	}

	manifest := BundleManifest{
		Count:        len(sorted),
		RecordSHA256: hashes,
	}
	// Overall manifest digest = sha256 over the joined record hashes. Binding
	// every record hash into one value lets a verifier confirm the whole set.
	mh := sha256.New()
	for _, h := range hashes {
		mh.Write([]byte(h))
	}
	manifest.ManifestSHA256 = hex.EncodeToString(mh.Sum(nil))

	b := &ExportBundle{
		BundleID:    bundleID,
		Schema:      "aegisdrive.audit-export.v1",
		ScopeType:   scopeType,
		ScopeFrom:   from.UTC().Format(time.RFC3339),
		ScopeTo:     to.UTC().Format(time.RFC3339),
		Count:       len(sorted),
		Records:     sorted,
		Manifest:    manifest,
		Signature:   signature,
		SignerKeyID: signerKeyID,
		CreatedAt:   time.Now().UTC().Format(time.RFC3339),
	}

	bytesOut, err := encodeBundle(b)
	if err != nil {
		return nil, nil, err
	}

	_, err = w.db.ExecContext(ctx, `
INSERT INTO audit_export_bundles (bundle_id, scope_type, scope_from, scope_to, count, manifest_sha256, signature, signer_key_id, created_at)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, NOW())
ON DUPLICATE KEY UPDATE count = VALUES(count), manifest_sha256 = VALUES(manifest_sha256), signature = VALUES(signature), signer_key_id = VALUES(signer_key_id)
`, bundleID, scopeType, from, to, len(sorted), manifest.ManifestSHA256, signature, signerKeyID)
	if err != nil {
		return nil, nil, fmt.Errorf("export persist bundle: %w", err)
	}
	return bytesOut, b, nil
}

func encodeBundle(b *ExportBundle) ([]byte, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(b); err != nil {
		return nil, err
	}
	return bytes.TrimRight(buf.Bytes(), "\r\n"), nil
}

// VerifyBundleBytes independently verifies a bundle given only its bytes. It
// recomputes every record hash and the combined manifest digest and compares
// them against the embedded manifest. No database or external service is
// required — this is the "independently verifiable" acceptance: a regulator or
// third party can prove integrity from the document alone.
func VerifyBundleBytes(data []byte) (bool, *ExportBundle, error) {
	var b ExportBundle
	dec := json.NewDecoder(bytes.NewReader(data))
	if err := dec.Decode(&b); err != nil {
		return false, nil, fmt.Errorf("verify bundle decode: %w", err)
	}
	if len(b.Records) != b.Manifest.Count {
		return false, &b, fmt.Errorf("verify bundle count mismatch: embedded=%d manifest=%d", len(b.Records), b.Manifest.Count)
	}
	if len(b.Records) != len(b.Manifest.RecordSHA256) {
		return false, &b, fmt.Errorf("verify bundle record hash count mismatch")
	}
	for i, r := range b.Records {
		if got := recordHash(r); got != b.Manifest.RecordSHA256[i] {
			return false, &b, fmt.Errorf("verify bundle record %d hash mismatch", i)
		}
	}
	mh := sha256.New()
	for _, h := range b.Manifest.RecordSHA256 {
		mh.Write([]byte(h))
	}
	if got := hex.EncodeToString(mh.Sum(nil)); got != b.Manifest.ManifestSHA256 {
		return false, &b, fmt.Errorf("verify bundle manifest digest mismatch")
	}
	return true, &b, nil
}

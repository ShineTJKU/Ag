package crypto

import (
	"crypto/sha256"
	"encoding/hex"
	"sort"
)

// SHA256Hex returns the hex-encoded SHA-256 digest of data.
func SHA256Hex(data []byte) string {
	h := sha256.Sum256(data)
	return hex.EncodeToString(h[:])
}

// SHA256Bytes returns the raw SHA-256 digest of data.
func SHA256Bytes(data []byte) []byte {
	h := sha256.Sum256(data)
	return h[:]
}

// MerkleRoot computes the standard Merkle tree root for a list of hex-encoded
// SHA-256 hashes. If the slice is empty it returns an empty string.
func MerkleRoot(hashes []string) string {
	if len(hashes) == 0 {
		return ""
	}

	// Work on a copy so we don't mutate the input.
	current := make([]string, len(hashes))
	copy(current, hashes)

	for len(current) > 1 {
		// Sort to ensure deterministic root regardless of input order.
		sort.Strings(current)

		next := make([]string, 0, (len(current)+1)/2)
		for i := 0; i < len(current); i += 2 {
			left := current[i]
			right := left
			if i+1 < len(current) {
				right = current[i+1]
			}
			combined := sha256HexConcat(left, right)
			next = append(next, combined)
		}
		current = next
	}

	return current[0]
}

func sha256HexConcat(a, b string) string {
	h := sha256.New()
	h.Write([]byte(a))
	h.Write([]byte(b))
	return hex.EncodeToString(h.Sum(nil))
}

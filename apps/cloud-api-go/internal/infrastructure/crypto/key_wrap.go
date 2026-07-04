package crypto

import (
	"crypto/sha256"
)

// DeriveKEK derives a 32-byte AES key from a secret string using SHA-256.
// In development the secret comes from env OTA_KEY_WRAP_SECRET.
// In production this would be replaced with Gateway public key wrapping / HSM.
func DeriveKEK(secret string) []byte {
	h := sha256.Sum256([]byte(secret))
	return h[:]
}

// WrapDataKey wraps (encrypts) a data key using AES-GCM with the given KEK.
// Returns the encrypted data key, the nonce used, and the auth tag.
func WrapDataKey(dataKey, kek []byte) (wrappedKey, wrapNonce, wrapAuthTag []byte, err error) {
	return AESGCMEncrypt(dataKey, kek)
}

// UnwrapDataKey unwraps (decrypts) a data key using AES-GCM with the given KEK.
func UnwrapDataKey(wrappedKey, kek, wrapNonce, wrapAuthTag []byte) ([]byte, error) {
	return AESGCMDecrypt(wrappedKey, kek, wrapNonce, wrapAuthTag)
}

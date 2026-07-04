package crypto

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"fmt"
	"io"
)

// AESGCMEncrypt encrypts plaintext using AES-256-GCM with the given 32-byte key.
// It returns the ciphertext (without the auth tag appended), the 12-byte nonce,
// and the 16-byte auth tag as separate values.
func AESGCMEncrypt(plaintext, key []byte) (ciphertext, nonce, tag []byte, err error) {
	if len(key) != 32 {
		return nil, nil, nil, fmt.Errorf("crypto: key must be 32 bytes for AES-256-GCM")
	}

	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("crypto: aes new cipher: %w", err)
	}

	aesgcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("crypto: new gcm: %w", err)
	}

	nonce = make([]byte, aesgcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, nil, nil, fmt.Errorf("crypto: generate nonce: %w", err)
	}

	out := aesgcm.Seal(nil, nonce, plaintext, nil)
	// GCM appends the 16-byte tag after the ciphertext.
	tagStart := len(out) - aesgcm.Overhead()
	ciphertext = out[:tagStart]
	tag = out[tagStart:]

	return ciphertext, nonce, tag, nil
}

// AESGCMDecrypt decrypts ciphertext using AES-256-GCM with the given key,
// 12-byte nonce, and 16-byte auth tag. The ciphertext must not have the tag
// appended.
func AESGCMDecrypt(ciphertext, key, nonce, tag []byte) ([]byte, error) {
	if len(key) != 32 {
		return nil, fmt.Errorf("crypto: key must be 32 bytes for AES-256-GCM")
	}

	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, fmt.Errorf("crypto: aes new cipher: %w", err)
	}

	aesgcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("crypto: new gcm: %w", err)
	}

	// Re-append the tag after the ciphertext so GCM can verify it.
	out := append(ciphertext, tag...)
	plaintext, err := aesgcm.Open(nil, nonce, out, nil)
	if err != nil {
		return nil, fmt.Errorf("crypto: gcm open: %w", err)
	}

	return plaintext, nil
}

// GenerateKey returns 32 cryptographically random bytes suitable for use as
// an AES-256 key.
func GenerateKey() []byte {
	key := make([]byte, 32)
	if _, err := io.ReadFull(rand.Reader, key); err != nil {
		panic(fmt.Sprintf("crypto: failed to generate key: %v", err))
	}
	return key
}

// GenerateNonce returns 12 cryptographically random bytes suitable for use as
// an AES-GCM nonce.
func GenerateNonce() []byte {
	nonce := make([]byte, 12)
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		panic(fmt.Sprintf("crypto: failed to generate nonce: %v", err))
	}
	return nonce
}

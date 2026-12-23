package websession

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
)

const tokenByteCount = 32

// newToken returns a random token with 256 bits of entropy.
func newToken() (string, error) {
	buf := make([]byte, tokenByteCount)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}

	return base64.RawURLEncoding.EncodeToString(buf), nil
}

// hashToken is what gets stored and looked up, so a leaked database does not leak usable tokens.
func hashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

package utils

import (
	"crypto/sha256"
	"encoding/hex"
)

// HashToken creates a SHA-256 hash of a token for secure storage
// We hash tokens before storing them in the database so that if the database
// is compromised, the actual tokens cannot be used
func HashToken(token string) string {
	hash := sha256.Sum256([]byte(token))
	return hex.EncodeToString(hash[:])
}

// VerifyToken checks if a token matches a stored hash
func VerifyToken(token, hash string) bool {
	return HashToken(token) == hash
}

// Package auth implements password hashing (argon2id) and HS256 session
// tokens for the MeshInspect API.
package auth

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
	"time"

	"golang.org/x/crypto/argon2"
)

// argon2id parameters: the OWASP-recommended baseline for interactive logins.
const (
	argonTime          = 1
	argonMemory        = 64 * 1024
	argonThreads uint8 = 4
	argonKeyLen        = 32
	saltLen            = 16
)

// HashPassword returns an argon2id PHC-style string:
// $argon2id$v=19$m=...,t=...,p=...$salt$hash (all base64).
func HashPassword(password string) (string, error) {
	salt := make([]byte, saltLen)
	if _, err := rand.Read(salt); err != nil {
		return "", fmt.Errorf("generate salt: %w", err)
	}
	hash := argon2.IDKey([]byte(password), salt, argonTime, argonMemory, argonThreads, argonKeyLen)
	encoded := fmt.Sprintf(
		"$argon2id$v=19$m=%d,t=%d,p=%d$%s$%s",
		argonMemory, argonTime, argonThreads,
		base64.RawStdEncoding.EncodeToString(salt),
		base64.RawStdEncoding.EncodeToString(hash),
	)
	return encoded, nil
}

// VerifyPassword compares a password against a stored hash in constant time.
func VerifyPassword(stored, password string) bool {
	parts := strings.Split(stored, "$")
	if len(parts) != 6 || parts[1] != "argon2id" {
		return false
	}
	var memory uint32
	var iters, threads uint32
	if _, err := fmt.Sscanf(parts[3], "m=%d,t=%d,p=%d", &memory, &iters, &threads); err != nil {
		return false
	}
	salt, err := base64.RawStdEncoding.DecodeString(parts[4])
	if err != nil {
		return false
	}
	want, err := base64.RawStdEncoding.DecodeString(parts[5])
	if err != nil {
		return false
	}
	got := argon2.IDKey([]byte(password), salt, iters, memory, uint8(threads), uint32(len(want)))
	return subtle.ConstantTimeCompare(got, want) == 1
}

// Token lifetime for session tokens.
const tokenTTL = 24 * time.Hour

// IssueToken signs an HS256 token carrying the user id and email.
func IssueToken(secret []byte, userID, email string) (string, error) {
	return signHS256(secret, map[string]any{
		"sub":   userID,
		"email": email,
		"exp":   time.Now().Add(tokenTTL).Unix(),
	})
}

// ParseToken verifies the signature and expiry, returning the user id.
func ParseToken(secret []byte, token string) (userID string, err error) {
	claims, err := verifyHS256(secret, token)
	if err != nil {
		return "", err
	}
	sub, ok := claims["sub"].(string)
	if !ok || sub == "" {
		return "", errors.New("token missing subject")
	}
	return sub, nil
}

package auth

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
)

// Minimal HS256 JSON web tokens: enough for session tokens, no extra
// dependency. Only the claims this API sets are ever produced.

const jwtHeader = `{"alg":"HS256","typ":"JWT"}`

func b64encode(data []byte) string {
	return base64.RawURLEncoding.EncodeToString(data)
}

func signHS256(secret []byte, claims map[string]any) (string, error) {
	header := b64encode([]byte(jwtHeader))
	payload, err := json.Marshal(claims)
	if err != nil {
		return "", fmt.Errorf("encode claims: %w", err)
	}
	body := header + "." + b64encode(payload)
	mac := hmac.New(sha256.New, secret)
	mac.Write([]byte(body))
	return body + "." + b64encode(mac.Sum(nil)), nil
}

func verifyHS256(secret []byte, token string) (map[string]any, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return nil, errors.New("malformed token")
	}
	body := parts[0] + "." + parts[1]
	mac := hmac.New(sha256.New, secret)
	mac.Write([]byte(body))
	if !hmac.Equal(mac.Sum(nil), decodeB64(parts[2])) {
		return nil, errors.New("signature mismatch")
	}
	var claims map[string]any
	if err := json.Unmarshal(decodeB64(parts[1]), &claims); err != nil {
		return nil, fmt.Errorf("decode claims: %w", err)
	}
	if exp, ok := claims["exp"].(float64); ok {
		if now := time.Now().Unix(); now > int64(exp) {
			return nil, errors.New("token expired")
		}
	} else {
		return nil, errors.New("token missing expiry")
	}
	return claims, nil
}

func decodeB64(s string) []byte {
	data, _ := base64.RawURLEncoding.DecodeString(s)
	return data
}

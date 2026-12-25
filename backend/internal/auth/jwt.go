package auth

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"log"
	"os"
	"strings"
	"time"
)

var (
	ErrInvalidToken = errors.New("invalid token")
	ErrExpiredToken = errors.New("token expired")
)

type Claims struct {
	PlayerID   string `json:"playerId"`
	PlayerName string `json:"playerName"`
	Role       string `json:"role"`      // "player" or "admin"
	TokenType  string `json:"type"`      // "access" or "refresh"
	Exp        int64  `json:"exp"`
	Iat        int64  `json:"iat"`
}

func getSecretKey() []byte {
	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		log.Fatal("JWT_SECRET is not set")
	}
	return []byte(secret)
}

// GenerateTokenPair creates a short-lived access token (15m) and a long-lived refresh token (7d).
func GenerateTokenPair(playerID, playerName, role string) (accessToken string, refreshToken string, err error) {
	if role == "" {
		role = "player"
	}
	now := time.Now()
	accessClaims := Claims{
		PlayerID:   playerID,
		PlayerName: playerName,
		Role:       role,
		TokenType:  "access",
		Iat:        now.Unix(),
		Exp:        now.Add(15 * time.Minute).Unix(),
	}
	refreshClaims := Claims{
		PlayerID:   playerID,
		PlayerName: playerName,
		Role:       role,
		TokenType:  "refresh",
		Iat:        now.Unix(),
		Exp:        now.Add(7 * 24 * time.Hour).Unix(),
	}

	accessToken, err = signJWT(accessClaims)
	if err != nil {
		return "", "", err
	}
	refreshToken, err = signJWT(refreshClaims)
	if err != nil {
		return "", "", err
	}
	return accessToken, refreshToken, nil
}

func signJWT(claims Claims) (string, error) {
	headerJSON := []byte(`{"alg":"HS256","typ":"JWT"}`)
	payloadJSON, err := json.Marshal(claims)
	if err != nil {
		return "", err
	}

	headerB64 := base64.RawURLEncoding.EncodeToString(headerJSON)
	payloadB64 := base64.RawURLEncoding.EncodeToString(payloadJSON)
	signingInput := headerB64 + "." + payloadB64

	mac := hmac.New(sha256.New, getSecretKey())
	mac.Write([]byte(signingInput))
	sigB64 := base64.RawURLEncoding.EncodeToString(mac.Sum(nil))

	return signingInput + "." + sigB64, nil
}

// VerifyJWT validates the signature, expiration, and expected token type ("access" or "refresh").
func VerifyJWT(tokenStr, expectedType string) (*Claims, error) {
	parts := strings.Split(tokenStr, ".")
	if len(parts) != 3 {
		return nil, ErrInvalidToken
	}

	signingInput := parts[0] + "." + parts[1]
	mac := hmac.New(sha256.New, getSecretKey())
	mac.Write([]byte(signingInput))
	expectedSig := mac.Sum(nil)

	actualSig, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil || !hmac.Equal(expectedSig, actualSig) {
		return nil, ErrInvalidToken
	}

	payloadBytes, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return nil, ErrInvalidToken
	}

	var claims Claims
	if err := json.Unmarshal(payloadBytes, &claims); err != nil {
		return nil, ErrInvalidToken
	}

	if claims.TokenType != expectedType {
		return nil, ErrInvalidToken
	}

	if time.Now().Unix() > claims.Exp {
		return nil, ErrExpiredToken
	}

	return &claims, nil
}

// HashPassword hashes a password with a random 16-byte salt.
func HashPassword(password string) string {
	salt := make([]byte, 16)
	_, _ = rand.Read(salt)
	saltHex := hex.EncodeToString(salt)
	sum := sha256.Sum256([]byte(saltHex + ":" + password))
	return saltHex + "$" + hex.EncodeToString(sum[:])
}

// CheckPassword verifies a password against a stored salted hash.
func CheckPassword(password, storedHash string) bool {
	parts := strings.Split(storedHash, "$")
	if len(parts) != 2 {
		return false
	}
	sum := sha256.Sum256([]byte(parts[0] + ":" + password))
	return hmac.Equal([]byte(hex.EncodeToString(sum[:])), []byte(parts[1]))
}

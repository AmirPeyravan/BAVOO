package domain

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"math/big"
	"regexp"
	"time"

	"github.com/bavoo/bavoo/packages/shared-technical-libraries/auth"
	"github.com/golang-jwt/jwt/v5"
)

var phoneRegex = regexp.MustCompile(`^\+[1-9]\d{6,14}$`)

func ValidatePhoneE164(phone string) bool {
	return phoneRegex.MatchString(phone)
}

func HashSecret(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}

func GenerateNumericOTP(devFixed string) (string, error) {
	if devFixed != "" {
		return devFixed, nil
	}
	n, err := rand.Int(rand.Reader, big.NewInt(900000))
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%06d", n.Int64()+100000), nil
}

func GenerateOpaqueToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

type KeyManager struct {
	Kid        string
	PrivateKey *rsa.PrivateKey
}

func NewKeyManager() (*KeyManager, error) {
	priv, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		return nil, err
	}
	return &KeyManager{
		Kid:        "bavoo-dev-key-1",
		PrivateKey: priv,
	}, nil
}

func (km *KeyManager) SignAccessToken(accountID, sessionID string, roles, perms []string, ttl time.Duration) (string, error) {
	now := time.Now().UTC()
	claims := auth.Claims{
		Roles:       roles,
		Permissions: perms,
		SessionID:   sessionID,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    "bavoo-identity",
			Subject:   accountID,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(ttl)),
		},
	}
	tok := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)
	tok.Header["kid"] = km.Kid
	return tok.SignedString(km.PrivateKey)
}

func (km *KeyManager) JWKS() map[string]any {
	pub := &km.PrivateKey.PublicKey
	nB64 := base64.RawURLEncoding.EncodeToString(pub.N.Bytes())
	eBytes := big.NewInt(int64(pub.E)).Bytes()
	eB64 := base64.RawURLEncoding.EncodeToString(eBytes)
	return map[string]any{
		"keys": []map[string]any{
			{
				"kid": km.Kid,
				"kty": "RSA",
				"alg": "RS256",
				"use": "sig",
				"n":   nB64,
				"e":   eB64,
			},
		},
	}
}

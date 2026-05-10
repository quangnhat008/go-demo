package utils

import (
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/spf13/viper"
)

// UserClaims định nghĩa cấu trúc payload của token
type UserClaims struct {
	ID          uint     `json:"id"`
	Username    string   `json:"username"`
	MSNV        string   `json:"msnv"`
	Role        string   `json:"user_type"`
	Permissions []string `json:"permissions"`
	Status      string   `json:"status"`
	jwt.RegisteredClaims
}

type TokenManager struct {
	privateKey *rsa.PrivateKey
	publicKey  *rsa.PublicKey
}

func NewTokenManager(privKeyStr, pubKeyStr string) (*TokenManager, error) {
	// 1. Giải mã Private Key
	block, _ := pem.Decode([]byte(privKeyStr))
	if block == nil {
		return nil, fmt.Errorf("failed to parse PEM block")
	}

	var privKey *rsa.PrivateKey

	// Thử parse theo PKCS#1 trước (BEGIN RSA PRIVATE KEY)
	if key, err := x509.ParsePKCS1PrivateKey(block.Bytes); err == nil {
		privKey = key
	} else {
		// Nếu lỗi, thử parse theo PKCS#8 (BEGIN PRIVATE KEY)
		key8, err8 := x509.ParsePKCS8PrivateKey(block.Bytes)
		if err8 != nil {
			return nil, fmt.Errorf("không thể parse key (cả PKCS1 và PKCS8): %v", err8)
		}

		// Ép kiểu từ interface{} sang *rsa.PrivateKey
		var ok bool
		privKey, ok = key8.(*rsa.PrivateKey)
		if !ok {
			return nil, fmt.Errorf("failed to parse PEM block")
		}
	}

	// Làm tương tự cho Public Key (PKCS#1 dùng ParsePKCS1PublicKey, PKCS#8/X509 dùng ParsePKIXPublicKey)
	blockPub, _ := pem.Decode([]byte(pubKeyStr))
	if blockPub == nil {
		return nil, fmt.Errorf("failed to parse PEM block")
	}

	pubKeyInterface, err := x509.ParsePKIXPublicKey(blockPub.Bytes)
	if err != nil {
		return nil, fmt.Errorf("failed to parse public key: %v", err)
	}
	pubKey, ok := pubKeyInterface.(*rsa.PublicKey)
	if !ok {
		return nil, fmt.Errorf("failed to parse PEM block")
	}

	return &TokenManager{
		privateKey: privKey,
		publicKey:  pubKey,
	}, nil
}

type TokenResponse struct {
	TokenType string `json:"token_type"`
	Token     string `json:"token"`
}

func (m *TokenManager) GenerateAccessToken(claims *UserClaims) (*TokenResponse, error) {
	// 2. Tạo token với thuật toán RS256
	token := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)

	// 3. Ký bằng Private Key
	signedString, err := token.SignedString(m.privateKey)
	if err != nil {
		return nil, fmt.Errorf("failed to sign token: %w", err)
	}

	return &TokenResponse{
		TokenType: "Bearer",
		Token:     signedString,
	}, nil
}

func (m *TokenManager) VerifyToken(tokenString string) (*UserClaims, error) {
	parser := jwt.NewParser(
		jwt.WithValidMethods([]string{jwt.SigningMethodRS256.Alg()}),
		jwt.WithIssuer(viper.GetString("JWT_ISSUER")), // phải match với lúc generate
		jwt.WithLeeway(2*time.Minute),                 // chống lệch giờ
		jwt.WithAudience(viper.GetString("JWT_AUDIENCE")),
	)

	claims := &UserClaims{}

	token, err := parser.ParseWithClaims(tokenString, claims, func(t *jwt.Token) (interface{}, error) {
		// Defense-in-depth: check lại alg
		if t.Method != jwt.SigningMethodRS256 {
			return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
		}
		return m.publicKey, nil
	})

	if err != nil {
		switch {
		case errors.Is(err, jwt.ErrTokenExpired):
			return nil, fmt.Errorf("token expired: %w", err)

		case errors.Is(err, jwt.ErrTokenNotValidYet):
			return nil, fmt.Errorf("token not active yet (nbf): %w", err)

		case errors.Is(err, jwt.ErrTokenMalformed):
			return nil, fmt.Errorf("malformed token: %w", err)

		case errors.Is(err, jwt.ErrTokenSignatureInvalid):
			return nil, fmt.Errorf("invalid signature: %w", err)

		default:
			return nil, fmt.Errorf("token invalid: %w", err)
		}
	}

	if !token.Valid {
		return nil, fmt.Errorf("failed to parse PEM block")
	}

	// Optional: validate thêm business logic
	if claims.ID == 0 {
		return nil, fmt.Errorf("failed to parse PEM block")
	}

	return claims, nil
}

func ExtractBearerToken(authHeader string) (string, error) {
	if authHeader == "" {
		return "", fmt.Errorf("failed to parse PEM block")
	}

	parts := strings.SplitN(authHeader, " ", 2)
	if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
		return "", fmt.Errorf("failed to parse PEM block")
	}

	return strings.TrimSpace(parts[1]), nil
}

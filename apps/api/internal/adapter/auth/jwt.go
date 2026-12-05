package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"strconv"
	"time"

	"zerebro/internal/adapter/config"
	"zerebro/internal/core/domain"
	"zerebro/internal/enums"

	"github.com/golang-jwt/jwt/v5"
)

type JWTIssuer struct {
	secret     []byte
	accessTTL  time.Duration
	refreshTTL time.Duration
}

type accessClaims struct {
	Email string `json:"email"`
	jwt.RegisteredClaims
}

func NewJWTIssuer(cfg *config.Auth) *JWTIssuer {
	return &JWTIssuer{
		secret:     []byte(cfg.JWTSecret),
		accessTTL:  cfg.AccessTTL,
		refreshTTL: cfg.RefreshTTL,
	}
}

func (j *JWTIssuer) IssueAccessToken(userID int64, email string) (string, time.Time, error) {
	now := time.Now().UTC()
	exp := now.Add(j.accessTTL)

	claims := accessClaims{
		Email: email,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   strconv.FormatInt(userID, 10),
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(exp),
		},
	}

	tok := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := tok.SignedString(j.secret)
	if err != nil {
		return "", time.Time{}, fmt.Errorf("jwt: sign failed: %w", err)
	}
	return signed, exp, nil
}

func (j *JWTIssuer) ParseAccessToken(tokenStr string) (int64, string, error) {
	parsed, err := jwt.ParseWithClaims(tokenStr, &accessClaims{}, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, domain.ErrUnauthorized
		}
		return j.secret, nil
	})
	if err != nil || !parsed.Valid {
		return 0, "", domain.ErrUnauthorized
	}

	claims, ok := parsed.Claims.(*accessClaims)
	if !ok || claims.Subject == "" {
		return 0, "", domain.ErrUnauthorized
	}

	uid, err := strconv.ParseInt(claims.Subject, 10, 64)
	if err != nil {
		return 0, "", domain.ErrUnauthorized
	}
	return uid, claims.Email, nil
}

func (j *JWTIssuer) GenerateRefreshToken() (string, string, error) {
	buf := make([]byte, enums.RefreshTokenBytes)
	if _, err := rand.Read(buf); err != nil {
		return "", "", fmt.Errorf("jwt: random refresh token failed: %w", err)
	}
	raw := base64.RawURLEncoding.EncodeToString(buf)
	return raw, j.HashRefreshToken(raw), nil
}

func (j *JWTIssuer) HashRefreshToken(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}

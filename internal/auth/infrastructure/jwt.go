package infrastructure

import (
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"

	domain "github.com/baiest/discipline/internal/auth/domain"
)

// jwtManager is the concrete JWTManager backed by HMAC-SHA256.
type jwtManager struct {
	secret        []byte
	accessExpiry  time.Duration
	refreshExpiry time.Duration
}

// NewJWTManager creates a JWTManager that signs with HS256.
func NewJWTManager(secret string, accessExpiry, refreshExpiry time.Duration) JWTManager {
	return &jwtManager{
		secret:        []byte(secret),
		accessExpiry:  accessExpiry,
		refreshExpiry: refreshExpiry,
	}
}

// accessClaims are the JWT claims for access tokens.
type accessClaims struct {
	jwt.RegisteredClaims
	UserID      int64    `json:"user_id"`
	Email       string   `json:"email"`
	Role        string   `json:"role"`
	PlanSlug    string   `json:"plan_slug"`
	Permissions []string `json:"permissions"`
}

// refreshClaims are the JWT claims for refresh tokens.
type refreshClaims struct {
	jwt.RegisteredClaims
	UserID int64 `json:"user_id"`
}

func (m *jwtManager) GenerateTokenPair(claims domain.TokenClaims) (*domain.TokenPair, error) {
	now := time.Now()

	// Access token.
	access := jwt.NewWithClaims(jwt.SigningMethodHS256, accessClaims{
		RegisteredClaims: jwt.RegisteredClaims{
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(m.accessExpiry)),
			Issuer:    "discipline-auth",
		},
		UserID:      claims.UserID,
		Email:       claims.Email,
		Role:        claims.Role,
		PlanSlug:    claims.PlanSlug,
		Permissions: claims.Permissions,
	})
	accessStr, err := access.SignedString(m.secret)
	if err != nil {
		return nil, fmt.Errorf("sign access token: %w", err)
	}

	// Refresh token.
	refresh := jwt.NewWithClaims(jwt.SigningMethodHS256, refreshClaims{
		RegisteredClaims: jwt.RegisteredClaims{
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(m.refreshExpiry)),
			Issuer:    "discipline-auth",
		},
		UserID: claims.UserID,
	})
	refreshStr, err := refresh.SignedString(m.secret)
	if err != nil {
		return nil, fmt.Errorf("sign refresh token: %w", err)
	}

	return &domain.TokenPair{
		AccessToken:  accessStr,
		RefreshToken: refreshStr,
		ExpiresIn:    int64(m.accessExpiry.Seconds()),
	}, nil
}

func (m *jwtManager) ParseToken(tokenString string) (*domain.TokenClaims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &accessClaims{}, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
		}
		return m.secret, nil
	})
	if err != nil {
		return nil, fmt.Errorf("parse access token: %w", err)
	}

	claims, ok := token.Claims.(*accessClaims)
	if !ok || !token.Valid {
		return nil, fmt.Errorf("invalid token claims")
	}

	return &domain.TokenClaims{
		UserID:      claims.UserID,
		Email:       claims.Email,
		Role:        claims.Role,
		PlanSlug:    claims.PlanSlug,
		Permissions: claims.Permissions,
	}, nil
}

func (m *jwtManager) ParseRefreshToken(tokenString string) (int64, error) {
	token, err := jwt.ParseWithClaims(tokenString, &refreshClaims{}, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
		}
		return m.secret, nil
	})
	if err != nil {
		return 0, fmt.Errorf("parse refresh token: %w", err)
	}

	claims, ok := token.Claims.(*refreshClaims)
	if !ok || !token.Valid {
		return 0, fmt.Errorf("invalid refresh token claims")
	}

	return claims.UserID, nil
}

// telegramLinkClaims are the JWT claims for Telegram link tokens.
type telegramLinkClaims struct {
	jwt.RegisteredClaims
	TelegramID int64  `json:"telegram_id"`
	Username   string `json:"username"`
	FirstName  string `json:"first_name"`
}

const telegramLinkExpiry = 24 * time.Hour

func (m *jwtManager) GenerateTelegramLinkToken(claims domain.TelegramLinkClaims) (string, error) {
	now := time.Now()
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, telegramLinkClaims{
		RegisteredClaims: jwt.RegisteredClaims{
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(telegramLinkExpiry)),
			Issuer:    "discipline-bot",
			Subject:   "telegram-link",
		},
		TelegramID: claims.TelegramID,
		Username:   claims.Username,
		FirstName:  claims.FirstName,
	})
	return token.SignedString(m.secret)
}

func (m *jwtManager) ParseTelegramLinkToken(tokenString string) (*domain.TelegramLinkClaims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &telegramLinkClaims{}, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
		}
		return m.secret, nil
	})
	if err != nil {
		return nil, fmt.Errorf("parse telegram link token: %w", err)
	}

	claims, ok := token.Claims.(*telegramLinkClaims)
	if !ok || !token.Valid {
		return nil, fmt.Errorf("invalid telegram link token")
	}
	if claims.Subject != "telegram-link" {
		return nil, fmt.Errorf("token is not a telegram link token")
	}

	return &domain.TelegramLinkClaims{
		TelegramID: claims.TelegramID,
		Username:   claims.Username,
		FirstName:  claims.FirstName,
	}, nil
}

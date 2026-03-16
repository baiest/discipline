package handler

import (
	"context"
	"net/http"
	"strings"

	domain "github.com/baiest/discipline/internal/auth/domain"
	"github.com/baiest/discipline/internal/auth/service"
)

type contextKey string

const claimsKey contextKey = "user_claims"

// AuthMiddleware validates Bearer tokens and injects claims into context.
type AuthMiddleware struct {
	authService service.AuthService
}

// NewAuthMiddleware creates a middleware that validates Bearer tokens.
func NewAuthMiddleware(authService service.AuthService) *AuthMiddleware {
	return &AuthMiddleware{authService: authService}
}

// Handler wraps an http.Handler, requiring a valid JWT.
func (m *AuthMiddleware) Handler(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		auth := r.Header.Get("Authorization")
		if !strings.HasPrefix(auth, "Bearer ") {
			writeError(w, http.StatusUnauthorized, "missing_token", "Authorization header required")
			return
		}

		token := strings.TrimPrefix(auth, "Bearer ")
		claims, err := m.authService.ValidateToken(r.Context(), token)
		if err != nil {
			writeError(w, http.StatusUnauthorized, "invalid_token", "Invalid or expired token")
			return
		}

		ctx := context.WithValue(r.Context(), claimsKey, claims)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// claimsFromContext extracts TokenClaims from the request context.
func claimsFromContext(ctx context.Context) (*domain.TokenClaims, bool) {
	claims, ok := ctx.Value(claimsKey).(*domain.TokenClaims)
	return claims, ok
}

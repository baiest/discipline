package middleware

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"

	domain "github.com/baiest/discipline/internal/auth/domain"
	"github.com/baiest/discipline/internal/api/client"
)

// ContextKey is the type for context value keys.
type ContextKey string

const (
	// UserClaimsKey is the context key for the authenticated user's claims.
	UserClaimsKey ContextKey = "user_claims"
)

// JWTAuth validates Bearer tokens via the Auth Service.
func JWTAuth(authClient client.AuthClient) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			auth := r.Header.Get("Authorization")
			if !strings.HasPrefix(auth, "Bearer ") {
				writeErr(w, http.StatusUnauthorized, "missing_token", "Authorization header required")
				return
			}

			token := strings.TrimPrefix(auth, "Bearer ")
			claims, err := authClient.ValidateToken(r.Context(), token)
			if err != nil {
				writeErr(w, http.StatusUnauthorized, "invalid_token", "Invalid or expired token")
				return
			}

			ctx := context.WithValue(r.Context(), UserClaimsKey, claims)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// ClaimsFromContext extracts TokenClaims from the request context.
func ClaimsFromContext(ctx context.Context) (*domain.TokenClaims, bool) {
	claims, ok := ctx.Value(UserClaimsKey).(*domain.TokenClaims)
	return claims, ok
}

func writeErr(w http.ResponseWriter, status int, code, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]any{
		"error": map[string]string{"code": code, "message": message},
	})
}

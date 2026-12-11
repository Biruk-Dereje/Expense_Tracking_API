package middleware

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"

	userservice "folderstructure/internal/service/user"
)

type authenticatedUserContextKey struct{}

func RequireAuth(issuer *userservice.TokenIssuer) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			parts := strings.Fields(r.Header.Get("Authorization"))
			if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
				writeUnauthorized(w)
				return
			}

			principal, err := issuer.Verify(parts[1])
			if err != nil {
				writeUnauthorized(w)
				return
			}

			ctx := context.WithValue(r.Context(), authenticatedUserContextKey{}, principal)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func RequireRole(requiredRole string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			principal, ok := AuthenticatedUserFromContext(r.Context())
			if !ok {
				writeUnauthorized(w)
				return
			}
			if principal.Role != requiredRole {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusForbidden)
				_ = json.NewEncoder(w).Encode(map[string]string{"error": "forbidden"})
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

func AuthenticatedUserFromContext(ctx context.Context) (userservice.AuthenticatedUser, bool) {
	principal, ok := ctx.Value(authenticatedUserContextKey{}).(userservice.AuthenticatedUser)
	return principal, ok
}

func writeUnauthorized(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusUnauthorized)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": "unauthorized"})
}

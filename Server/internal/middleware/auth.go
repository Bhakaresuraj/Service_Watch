package middleware

import (
	"context"
	"net/http"
	"strings"

	"github.com/Bhakaresuraj/Service_Watch/Server/internal/utils"
)

type contextKey string

const userIDKey contextKey = "userID"

// Auth protects a route. It reads "Authorization: Bearer <token>",
// verifies the JWT and stores the user ID in the request context.
func Auth(secret string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			header := r.Header.Get("Authorization")

			token, found := strings.CutPrefix(header, "Bearer ")
			if !found || token == "" {
				utils.WriteError(w, http.StatusUnauthorized, "missing or invalid authorization header")
				return
			}

			userID, err := utils.ParseToken(token, secret)
			if err != nil {
				utils.WriteError(w, http.StatusUnauthorized, "invalid or expired token")
				return
			}

			ctx := context.WithValue(r.Context(), userIDKey, userID)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// UserID returns the logged-in user's ID from the request context.
func UserID(r *http.Request) string {
	id, _ := r.Context().Value(userIDKey).(string)
	return id
}

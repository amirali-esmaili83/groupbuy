package middleware

import (
	"context"
	"log/slog"
	"net/http"
	"strings"

	"github.com/amirali-esmaili83/groupbuy/services/campaign/internal/httpx"
	"github.com/google/uuid"
)

type ctxKey struct{}

func Auth(parse func(string) (uuid.UUID, error)) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			token, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
			if !ok || token == "" {
				httpx.WriteError(w, http.StatusUnauthorized, "missing bearer token")
				return
			}

			userID, err := parse(token)
			if err != nil {
				slog.Warn("invalid token", "error", err)
				httpx.WriteError(w, http.StatusUnauthorized, "invalid or expired token")
				return
			}

			ctx := context.WithValue(r.Context(), ctxKey{}, userID)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func UserIDFromContext(ctx context.Context) (uuid.UUID, bool) {
	userID, ok := ctx.Value(ctxKey{}).(uuid.UUID)
	return userID, ok
}

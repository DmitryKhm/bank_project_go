package middleware

import (
	"bank-api/internal/utils"
	"context"
	"net/http"
	"strings"
)

type ctxKey string

const UserIDKey ctxKey = "userID"

func Auth(secret string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			h := r.Header.Get("Authorization")
			if h == "" {
				utils.Error(w, http.StatusUnauthorized, "Authorization header required")
				return
			}
			if !strings.HasPrefix(h, "Bearer ") {
				utils.Error(w, http.StatusUnauthorized, "Authorization header must use Bearer scheme")
				return
			}
			token := strings.TrimPrefix(h, "Bearer ")
			userID, err := utils.ParseJWT(token, secret)
			if err != nil {
				utils.Error(w, http.StatusUnauthorized, "invalid token")
				return
			}
			ctx := context.WithValue(r.Context(), UserIDKey, userID)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}
func UserID(r *http.Request) string { v, _ := r.Context().Value(UserIDKey).(string); return v }

package middleware

import (
	"context"
	"f/internal/domain"
	"f/internal/service"
	"net/http"
	"strings"
)

type key string

const sessionKey key = "session"

func SessionFrom(r *http.Request) (domain.Session, bool) {
	v, ok := r.Context().Value(sessionKey).(domain.Session)
	return v, ok
}
func RequireAuth(auth *service.Auth, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
		if token == "" {
			http.Error(w, "需要登录", http.StatusUnauthorized)
			return
		}
		s, _, err := auth.Session(token)
		if err != nil {
			http.Error(w, "会话已过期", http.StatusUnauthorized)
			return
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), sessionKey, s)))
	})
}

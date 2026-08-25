package middleware

import (
	"f/pkg/metrics"
	"log"
	"net/http"
	"time"
)

func Logging(reg *metrics.Registry, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		reg.Request()
		next.ServeHTTP(w, r)
		elapsed := time.Since(start).Milliseconds()
		reg.Observe(r.Method+" "+r.URL.Path, elapsed)
		log.Printf("method=%s path=%s duration_ms=%d", r.Method, r.URL.Path, elapsed)
	})
}

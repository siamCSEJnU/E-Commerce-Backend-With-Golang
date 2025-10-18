package middleware

import (
	"log"
	"net/http"
	"time"
)

func Logger(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		log.Println("Request received at middleware/logger")

		next.ServeHTTP(w, r)

		duration := time.Since(start)

		log.Println("Request processed in middleware/logger")

		log.Println(r.Method, r.URL.Path, duration)
	})
}

package handlers

import (
	services "infra/services"
	"log"
	"net/http"
	"strconv"
	"time"
)

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(code int) {
	r.status = code
	r.ResponseWriter.WriteHeader(code)
}

// Middleware that records metrics
func MetricsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		recorder := &statusRecorder{ResponseWriter: w, status: 200}

		next.ServeHTTP(recorder, r)

		duration := time.Since(start).Seconds()
		statusCode := strconv.Itoa(recorder.status)

		// Observe duration
		services.HttpDuration.WithLabelValues(r.URL.Path, r.Method, statusCode).Observe(duration)

		// Count request
		services.HttpRequestsTotal.WithLabelValues(r.URL.Path, r.Method, statusCode).Inc()

		log.Printf("Request: %s %s -> %d (%.4fs)", r.Method, r.URL.Path, recorder.status, duration)
	})
}

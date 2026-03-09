package goapi

import (
	"log"
	"net/http"
	"time"
)

type statusRecorder struct {
	http.ResponseWriter
	statusCode int
}

func (rec *statusRecorder) WriteHeader(code int) {
	rec.statusCode = code
	rec.ResponseWriter.WriteHeader(code)
}

func (r *Router) Use(mw func(http.Handler) http.Handler) {
	r.middleware = append(r.middleware, mw)
}

func (r *Router) chain(h http.Handler) http.Handler {
	for i := len(r.middleware) - 1; i >= 0; i-- {
		h = r.middleware[i](h)
	}
	return h
}

func LoggingMiddleware(next http.Handler) http.Handler {
	// We use http.HandlerFunc to turn this anonymous function into a valid Handler!
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// --- BEFORE THE HANDLER ---
		start := time.Now()

		// Initialize our custom recorder. Default to 200 OK.
		recorder := &statusRecorder{
			ResponseWriter: w,
			statusCode:     http.StatusOK,
		}

		// Pass the request to the NEXT handler, but give it our custom recorder
		// instead of the standard ResponseWriter.
		next.ServeHTTP(recorder, r)

		// --- AFTER THE HANDLER ---
		duration := time.Since(start)

		// Log the results
		log.Printf("[LOG] %s | %s | Status: %d | Time: %v",
			r.Method,
			r.URL.Path,
			recorder.statusCode,
			duration,
		)
	})
}

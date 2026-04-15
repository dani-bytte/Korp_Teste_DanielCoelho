package httpmiddleware

import (
	"log"
	"net/http"
	"time"
)

func Logger(serviceName string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			startedAt := time.Now()
			rec := &statusRecorder{ResponseWriter: w, statusCode: http.StatusOK}

			next.ServeHTTP(rec, r)

			requestID := GetRequestID(r.Context())
			duration := time.Since(startedAt)

			log.Printf(
				"service=%s method=%s path=%s status=%d duration=%s requestId=%s remote=%s",
				serviceName,
				r.Method,
				r.URL.Path,
				rec.statusCode,
				duration,
				requestID,
				r.RemoteAddr,
			)
		})
	}
}

type statusRecorder struct {
	http.ResponseWriter
	statusCode int
}

func (r *statusRecorder) WriteHeader(statusCode int) {
	r.statusCode = statusCode
	r.ResponseWriter.WriteHeader(statusCode)
}

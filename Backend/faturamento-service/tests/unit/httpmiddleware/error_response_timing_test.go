package httpmiddleware_test

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"korp/faturamento-service/internal/httpmiddleware"
)

func TestErrorResponseTimingAppliesMinimumDelay(t *testing.T) {
	minDelay := 120 * time.Millisecond

	handler := httpmiddleware.ErrorResponseTiming(minDelay)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		httpmiddleware.SleepUntilMinErrorDuration(r.Context())
		w.WriteHeader(http.StatusBadRequest)
	}))

	request := httptest.NewRequest(http.MethodGet, "/", nil)
	recorder := httptest.NewRecorder()

	started := time.Now()
	handler.ServeHTTP(recorder, request)
	duration := time.Since(started)

	if duration < minDelay {
		t.Fatalf("expected duration >= %s, got %s", minDelay, duration)
	}
}

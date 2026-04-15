package httpmiddleware

import (
	"context"
	"net/http"
	"time"
)

type timingContextKey string

const (
	errorStartedAtKey   timingContextKey = "error_started_at"
	errorMinDurationKey timingContextKey = "error_min_duration"
)

func ErrorResponseTiming(minDuration time.Duration) func(http.Handler) http.Handler {
	if minDuration < 0 {
		minDuration = 0
	}

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ctx := context.WithValue(r.Context(), errorStartedAtKey, time.Now())
			ctx = context.WithValue(ctx, errorMinDurationKey, minDuration)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func SleepUntilMinErrorDuration(ctx context.Context) {
	startedAt, ok := ctx.Value(errorStartedAtKey).(time.Time)
	if !ok {
		return
	}

	minDuration, ok := ctx.Value(errorMinDurationKey).(time.Duration)
	if !ok || minDuration <= 0 {
		return
	}

	if remaining := minDuration - time.Since(startedAt); remaining > 0 {
		time.Sleep(remaining)
	}
}

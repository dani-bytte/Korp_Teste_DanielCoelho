package handlers

import (
	"encoding/json"
	"net/http"
	"time"

	"korp/faturamento-service/internal/httpmiddleware"
)

type healthResponse struct {
	Status    string    `json:"status"`
	Service   string    `json:"service"`
	Time      time.Time `json:"time"`
	RequestID string    `json:"requestId,omitempty"`
}

func Health(serviceName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		response := healthResponse{
			Status:    "ok",
			Service:   serviceName,
			Time:      time.Now().UTC(),
			RequestID: httpmiddleware.GetRequestID(r.Context()),
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(response)
	}
}

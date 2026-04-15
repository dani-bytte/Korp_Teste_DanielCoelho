package handlers

import (
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"

	"korp/faturamento-service/internal/apierror"
	"korp/faturamento-service/internal/httpmiddleware"
)

var ErrUnsupportedMediaType = errors.New("unsupported media type")

func decodeJSON(w http.ResponseWriter, r *http.Request, dst any) error {
	contentType := r.Header.Get("Content-Type")
	mediaType, _, err := mime.ParseMediaType(contentType)
	if err != nil || mediaType != "application/json" {
		return ErrUnsupportedMediaType
	}

	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(dst); err != nil {
		return err
	}

	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return errors.New("request body must contain a single JSON object")
	}

	return nil
}

func writeJSON(w http.ResponseWriter, statusCode int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	if payload == nil {
		return
	}

	_ = json.NewEncoder(w).Encode(payload)
}

func writeAPIError(w http.ResponseWriter, r *http.Request, statusCode int, code string) {
	httpmiddleware.SleepUntilMinErrorDuration(r.Context())
	requestID := httpmiddleware.GetRequestID(r.Context())
	writeJSON(w, statusCode, apierror.New(code, apierror.MessageForCode(code), requestID))
}

package estoque

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"korp/faturamento-service/internal/domain"
)

type Client struct {
	baseURL    string
	httpClient *http.Client
}

type baixarEstoqueRequest struct {
	Itens []domain.BaixaEstoqueItem `json:"itens"`
}

type errorResponse struct {
	Code      string `json:"code"`
	Message   string `json:"message"`
	RequestID string `json:"requestId"`
}

type APIError struct {
	StatusCode int
	Code       string
	Message    string
}

func (e *APIError) Error() string {
	if strings.TrimSpace(e.Code) == "" {
		return fmt.Sprintf("stock service returned status %d", e.StatusCode)
	}

	return fmt.Sprintf("stock service returned status=%d code=%s message=%s", e.StatusCode, e.Code, e.Message)
}

func IsAPIErrorCode(err error, code string) bool {
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		return false
	}

	return strings.EqualFold(strings.TrimSpace(apiErr.Code), strings.TrimSpace(code))
}

func NewClient(baseURL string, timeout time.Duration) *Client {
	if timeout <= 0 {
		timeout = 5 * time.Second
	}

	return &Client{
		baseURL: strings.TrimRight(strings.TrimSpace(baseURL), "/"),
		httpClient: &http.Client{
			Timeout: timeout,
		},
	}
}

func (c *Client) BaixarEstoque(ctx context.Context, itens []domain.BaixaEstoqueItem) error {
	requestBody, err := json.Marshal(baixarEstoqueRequest{Itens: itens})
	if err != nil {
		return fmt.Errorf("failed to marshal stock request: %w", err)
	}

	request, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/api/estoque/baixar", bytes.NewReader(requestBody))
	if err != nil {
		return fmt.Errorf("failed to create stock request: %w", err)
	}

	request.Header.Set("Content-Type", "application/json")

	response, err := c.httpClient.Do(request)
	if err != nil {
		return fmt.Errorf("failed to call stock service: %w", err)
	}
	defer func() {
		_ = response.Body.Close()
	}()

	if response.StatusCode >= 200 && response.StatusCode < 300 {
		return nil
	}

	var apiErr errorResponse
	if decodeErr := json.NewDecoder(response.Body).Decode(&apiErr); decodeErr == nil && strings.TrimSpace(apiErr.Code) != "" {
		return &APIError{
			StatusCode: response.StatusCode,
			Code:       strings.TrimSpace(apiErr.Code),
			Message:    strings.TrimSpace(apiErr.Message),
		}
	}

	return &APIError{StatusCode: response.StatusCode}
}

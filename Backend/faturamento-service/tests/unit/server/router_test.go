package server_test

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"korp/faturamento-service/internal/config"
	"korp/faturamento-service/internal/domain"
	"korp/faturamento-service/internal/handlers"
	"korp/faturamento-service/internal/server"
	"korp/faturamento-service/internal/service"
)

type stubNotaFiscalService struct {
	createFn func(context.Context, domain.CreateNotaFiscalInput) (domain.NotaFiscalDetalhe, error)
}

func (s *stubNotaFiscalService) CreateNotaFiscal(ctx context.Context, input domain.CreateNotaFiscalInput) (domain.NotaFiscalDetalhe, error) {
	if s.createFn != nil {
		return s.createFn(ctx, input)
	}
	return domain.NotaFiscalDetalhe{}, nil
}

func (s *stubNotaFiscalService) ListNotasFiscais(context.Context) ([]domain.NotaFiscal, error) {
	return nil, nil
}

func (s *stubNotaFiscalService) GetNotaFiscalDetalhe(context.Context, string) (domain.NotaFiscalDetalhe, error) {
	return domain.NotaFiscalDetalhe{}, nil
}

func (s *stubNotaFiscalService) AddItensNotaFiscal(context.Context, string, domain.AddItensNotaFiscalInput) (domain.NotaFiscalDetalhe, error) {
	return domain.NotaFiscalDetalhe{}, nil
}

func (s *stubNotaFiscalService) ImprimirNotaFiscal(context.Context, string) (domain.NotaFiscalDetalhe, error) {
	return domain.NotaFiscalDetalhe{}, nil
}

func newRouterForTests(t *testing.T, maxRequests int, minDuration time.Duration, createErr error) http.Handler {
	t.Helper()

	cfg := config.Config{
		ServiceName:              "faturamento-service",
		AllowedOrigins:           []string{"http://frontend.local"},
		RateLimitRequests:        maxRequests,
		RateLimitWindow:          time.Minute,
		ErrorResponseMinDuration: minDuration,
	}

	handler := handlers.NewNotaFiscalHandler(&stubNotaFiscalService{
		createFn: func(context.Context, domain.CreateNotaFiscalInput) (domain.NotaFiscalDetalhe, error) {
			if createErr != nil {
				return domain.NotaFiscalDetalhe{}, createErr
			}
			return domain.NotaFiscalDetalhe{}, nil
		},
	})

	return server.NewRouter(cfg, handler)
}

func TestNewRouterAppliesCORSHeaders(t *testing.T) {
	router := newRouterForTests(t, 100, 1*time.Millisecond, nil)

	req := httptest.NewRequest(http.MethodOptions, "/api/health", nil)
	req.Header.Set("Origin", "http://frontend.local")
	req.Header.Set("Access-Control-Request-Method", http.MethodGet)
	req.RemoteAddr = "127.0.0.1:12345"

	res := httptest.NewRecorder()
	router.ServeHTTP(res, req)

	if res.Header().Get("Access-Control-Allow-Origin") != "http://frontend.local" {
		t.Fatalf("expected CORS allow-origin header, got %q", res.Header().Get("Access-Control-Allow-Origin"))
	}
}

func TestNewRouterAppliesErrorResponseTimingOnRealRoute(t *testing.T) {
	minDuration := 90 * time.Millisecond
	router := newRouterForTests(t, 100, minDuration, service.ErrValidation)

	body := bytes.NewBufferString(`{"itens":[{"produtoId":"01900000-0000-7000-8000-000000000001","codigoProduto":"P001","descricaoProduto":"Produto","quantidade":1}]}`)
	req := httptest.NewRequest(http.MethodPost, "/api/notas-fiscais", body)
	req.Header.Set("Content-Type", "application/json")
	req.RemoteAddr = "10.0.0.2:9000"

	res := httptest.NewRecorder()
	started := time.Now()
	router.ServeHTTP(res, req)
	duration := time.Since(started)

	if res.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, res.Code)
	}

	if duration < minDuration {
		t.Fatalf("expected duration >= %s, got %s", minDuration, duration)
	}
}

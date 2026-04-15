package api_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"korp/estoque-service/internal/apierror"
	"korp/estoque-service/internal/domain"
	"korp/estoque-service/internal/handlers"
	"korp/estoque-service/internal/httpmiddleware"
	"korp/estoque-service/internal/service"

	"github.com/go-chi/chi/v5"
)

type fakeProdutoService struct {
	createFn        func(context.Context, domain.UpsertProdutoInput) (domain.Produto, error)
	listFn          func(context.Context) ([]domain.Produto, error)
	getFn           func(context.Context, string) (domain.Produto, error)
	updateFn        func(context.Context, string, domain.UpsertProdutoInput) (domain.Produto, error)
	baixarFn        func(context.Context, domain.BaixarEstoqueInput) error
	createWasCalled bool
	baixarWasCalled bool
}

func (f *fakeProdutoService) CreateProduto(ctx context.Context, input domain.UpsertProdutoInput) (domain.Produto, error) {
	f.createWasCalled = true
	if f.createFn == nil {
		return domain.Produto{}, errors.New("unexpected CreateProduto call")
	}
	return f.createFn(ctx, input)
}

func (f *fakeProdutoService) ListProdutos(ctx context.Context) ([]domain.Produto, error) {
	if f.listFn == nil {
		return nil, errors.New("unexpected ListProdutos call")
	}
	return f.listFn(ctx)
}

func (f *fakeProdutoService) GetProdutoByID(ctx context.Context, produtoID string) (domain.Produto, error) {
	if f.getFn == nil {
		return domain.Produto{}, errors.New("unexpected GetProdutoByID call")
	}
	return f.getFn(ctx, produtoID)
}

func (f *fakeProdutoService) UpdateProduto(ctx context.Context, produtoID string, input domain.UpsertProdutoInput) (domain.Produto, error) {
	if f.updateFn == nil {
		return domain.Produto{}, errors.New("unexpected UpdateProduto call")
	}
	return f.updateFn(ctx, produtoID, input)
}

func (f *fakeProdutoService) BaixarEstoque(ctx context.Context, input domain.BaixarEstoqueInput) error {
	f.baixarWasCalled = true
	if f.baixarFn == nil {
		return errors.New("unexpected BaixarEstoque call")
	}
	return f.baixarFn(ctx, input)
}

func TestCreateProdutoReturnsCreatedPayload(t *testing.T) {
	now := time.Date(2026, 4, 13, 10, 0, 0, 0, time.UTC)
	fake := &fakeProdutoService{
		createFn: func(_ context.Context, input domain.UpsertProdutoInput) (domain.Produto, error) {
			if input.Codigo != "P001" || input.Descricao != "Produto teste" || input.Saldo != 10 {
				t.Fatalf("unexpected input: %#v", input)
			}
			return domain.Produto{
				ID:           "01900000-0000-7000-8000-000000000001",
				Codigo:       input.Codigo,
				Descricao:    input.Descricao,
				Saldo:        input.Saldo,
				CriadoEm:     now,
				AtualizadoEm: now,
			}, nil
		},
	}

	recorder := performEstoqueRequest(handlers.NewProdutoHandler(fake, false), http.MethodPost, "/api/produtos", `{
		"codigo": "P001",
		"descricao": "Produto teste",
		"saldo": 10
	}`)

	if recorder.Code != http.StatusCreated {
		t.Fatalf("expected status %d, got %d: %s", http.StatusCreated, recorder.Code, recorder.Body.String())
	}

	var response domain.Produto
	decodeResponse(t, recorder, &response)

	if response.ID == "" || response.Codigo != "P001" || response.Saldo != 10 {
		t.Fatalf("unexpected response: %#v", response)
	}
}

func TestCreateProdutoRejectsInvalidJSON(t *testing.T) {
	fake := &fakeProdutoService{}
	recorder := performEstoqueRequest(handlers.NewProdutoHandler(fake, false), http.MethodPost, "/api/produtos", `{"codigo":`)

	assertAPIError(t, recorder, http.StatusBadRequest, "INVALID_JSON")
}

func TestCreateProdutoRejectsMissingContentType(t *testing.T) {
	fake := &fakeProdutoService{}
	recorder := performEstoqueRequestWithContentType(handlers.NewProdutoHandler(fake, false), http.MethodPost, "/api/produtos", `{"codigo":"P001","descricao":"Produto","saldo":1}`, "")

	assertAPIError(t, recorder, http.StatusUnsupportedMediaType, "UNSUPPORTED_MEDIA_TYPE")
}

func TestCreateProdutoRejectsNonJSONContentType(t *testing.T) {
	fake := &fakeProdutoService{}
	recorder := performEstoqueRequestWithContentType(handlers.NewProdutoHandler(fake, false), http.MethodPost, "/api/produtos", `{"codigo":"P001","descricao":"Produto","saldo":1}`, "text/plain")

	assertAPIError(t, recorder, http.StatusUnsupportedMediaType, "UNSUPPORTED_MEDIA_TYPE")
}

func TestCreateProdutoMapsMissingRequiredFieldsToValidationError(t *testing.T) {
	handler := handlers.NewProdutoHandler(service.NewProdutoService(nil), false)
	recorder := performEstoqueRequest(handler, http.MethodPost, "/api/produtos", `{
		"codigo": "",
		"descricao": "Produto sem codigo",
		"saldo": 10
	}`)

	assertAPIError(t, recorder, http.StatusBadRequest, "VALIDATION_ERROR")
}

func TestCreateProdutoRejectsZeroSaldoAndDoesNotCallService(t *testing.T) {
	fake := &fakeProdutoService{}
	recorder := performEstoqueRequest(handlers.NewProdutoHandler(fake, false), http.MethodPost, "/api/produtos", `{
		"codigo": "P001",
		"descricao": "Produto sem saldo inicial",
		"saldo": 0
	}`)

	assertAPIError(t, recorder, http.StatusBadRequest, "VALIDATION_ERROR")

	if fake.createWasCalled {
		t.Fatal("product service should not be called when saldo inicial is zero")
	}
}

func TestUpdateProdutoRejectsMissingContentType(t *testing.T) {
	fake := &fakeProdutoService{}
	recorder := performEstoqueRequestWithContentType(handlers.NewProdutoHandler(fake, false), http.MethodPut, "/api/produtos/01900000-0000-7000-8000-000000000001", `{"codigo":"P001","descricao":"Produto","saldo":1}`, "")

	assertAPIError(t, recorder, http.StatusUnsupportedMediaType, "UNSUPPORTED_MEDIA_TYPE")
}

func TestUpdateProdutoRejectsNonJSONContentType(t *testing.T) {
	fake := &fakeProdutoService{}
	recorder := performEstoqueRequestWithContentType(handlers.NewProdutoHandler(fake, false), http.MethodPut, "/api/produtos/01900000-0000-7000-8000-000000000001", `{"codigo":"P001","descricao":"Produto","saldo":1}`, "text/plain")

	assertAPIError(t, recorder, http.StatusUnsupportedMediaType, "UNSUPPORTED_MEDIA_TYPE")
}

func TestUpdateProdutoReturnsUpdatedPayload(t *testing.T) {
	now := time.Date(2026, 4, 13, 10, 0, 0, 0, time.UTC)
	fake := &fakeProdutoService{
		updateFn: func(_ context.Context, produtoID string, input domain.UpsertProdutoInput) (domain.Produto, error) {
			if produtoID != "01900000-0000-7000-8000-000000000001" {
				t.Fatalf("unexpected product id: %s", produtoID)
			}
			if input.Codigo != "P002" || input.Descricao != "Produto atualizado" || input.Saldo != 8 {
				t.Fatalf("unexpected input: %#v", input)
			}
			return domain.Produto{
				ID:           produtoID,
				Codigo:       input.Codigo,
				Descricao:    input.Descricao,
				Saldo:        input.Saldo,
				CriadoEm:     now,
				AtualizadoEm: now,
			}, nil
		},
	}

	recorder := performEstoqueRequest(handlers.NewProdutoHandler(fake, false), http.MethodPut, "/api/produtos/01900000-0000-7000-8000-000000000001", `{
		"codigo": "P002",
		"descricao": "Produto atualizado",
		"saldo": 8
	}`)

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d: %s", http.StatusOK, recorder.Code, recorder.Body.String())
	}

	var response domain.Produto
	decodeResponse(t, recorder, &response)

	if response.ID != "01900000-0000-7000-8000-000000000001" || response.Codigo != "P002" || response.Saldo != 8 {
		t.Fatalf("unexpected response: %#v", response)
	}
}

func TestCreateProdutoMapsOverlongFieldsToValidationError(t *testing.T) {
	handler := handlers.NewProdutoHandler(service.NewProdutoService(nil), false)

	tests := []struct {
		name string
		body string
	}{
		{
			name: "codigo above max length",
			body: `{"codigo":"` + strings.Repeat("C", domain.ProdutoCodigoMaxLength+1) + `","descricao":"Produto","saldo":1}`,
		},
		{
			name: "descricao above max length",
			body: `{"codigo":"P001","descricao":"` + strings.Repeat("D", domain.ProdutoDescricaoMaxLength+1) + `","saldo":1}`,
		},
		{
			name: "unicode codigo above max length",
			body: `{"codigo":"` + strings.Repeat("ç", domain.ProdutoCodigoMaxLength+1) + `","descricao":"Produto","saldo":1}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			recorder := performEstoqueRequest(handler, http.MethodPost, "/api/produtos", tt.body)
			assertAPIError(t, recorder, http.StatusBadRequest, "VALIDATION_ERROR")
		})
	}
}

func TestBaixarEstoqueSimulatedFailureDoesNotCallService(t *testing.T) {
	fake := &fakeProdutoService{}
	recorder := performEstoqueRequest(handlers.NewProdutoHandler(fake, true), http.MethodPost, "/api/estoque/baixar", `{
		"itens": [{"produtoId": "01900000-0000-7000-8000-000000000001", "quantidade": 1}]
	}`)

	assertAPIError(t, recorder, http.StatusServiceUnavailable, "STOCK_SERVICE_FAILURE")

	if fake.baixarWasCalled {
		t.Fatal("stock service should not be called when simulated failure is enabled")
	}
}

func TestBaixarEstoqueRejectsMissingContentType(t *testing.T) {
	fake := &fakeProdutoService{}
	recorder := performEstoqueRequestWithContentType(handlers.NewProdutoHandler(fake, false), http.MethodPost, "/api/estoque/baixar", `{"itens":[{"produtoId":"01900000-0000-7000-8000-000000000001","quantidade":1}]}`, "")

	assertAPIError(t, recorder, http.StatusUnsupportedMediaType, "UNSUPPORTED_MEDIA_TYPE")
}

func TestBaixarEstoqueRejectsNonJSONContentType(t *testing.T) {
	fake := &fakeProdutoService{}
	recorder := performEstoqueRequestWithContentType(handlers.NewProdutoHandler(fake, false), http.MethodPost, "/api/estoque/baixar", `{"itens":[{"produtoId":"01900000-0000-7000-8000-000000000001","quantidade":1}]}`, "text/plain")

	assertAPIError(t, recorder, http.StatusUnsupportedMediaType, "UNSUPPORTED_MEDIA_TYPE")
}

func TestBaixarEstoqueMapsSaldoInsuficienteToConflict(t *testing.T) {
	fake := &fakeProdutoService{
		baixarFn: func(_ context.Context, input domain.BaixarEstoqueInput) error {
			if len(input.Itens) != 1 || input.Itens[0].Quantidade != 2 {
				t.Fatalf("unexpected input: %#v", input)
			}
			return service.ErrSaldoInsuficiente
		},
	}

	recorder := performEstoqueRequest(handlers.NewProdutoHandler(fake, false), http.MethodPost, "/api/estoque/baixar", `{
		"itens": [{"produtoId": "01900000-0000-7000-8000-000000000001", "quantidade": 2}]
	}`)

	assertAPIError(t, recorder, http.StatusConflict, "SALDO_INSUFICIENTE")
}

func performEstoqueRequest(handler *handlers.ProdutoHandler, method, path, body string) *httptest.ResponseRecorder {
	return performEstoqueRequestWithContentType(handler, method, path, body, "application/json")
}

func performEstoqueRequestWithContentType(handler *handlers.ProdutoHandler, method, path, body, contentType string) *httptest.ResponseRecorder {
	router := chi.NewRouter()
	router.Use(httpmiddleware.RequestID)
	router.Route("/api", handler.RegisterRoutes)

	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(method, path, bytes.NewBufferString(body))
	if contentType != "" {
		request.Header.Set("Content-Type", contentType)
	}

	router.ServeHTTP(recorder, request)
	return recorder
}

func assertAPIError(t *testing.T, recorder *httptest.ResponseRecorder, expectedStatus int, expectedCode string) {
	t.Helper()

	if recorder.Code != expectedStatus {
		t.Fatalf("expected status %d, got %d: %s", expectedStatus, recorder.Code, recorder.Body.String())
	}

	var response struct {
		Code      string `json:"code"`
		Message   string `json:"message"`
		RequestID string `json:"requestId"`
	}
	decodeResponse(t, recorder, &response)

	if response.Code != expectedCode {
		t.Fatalf("expected error code %q, got %q", expectedCode, response.Code)
	}

	if response.Message != apierror.MessageForCode(expectedCode) {
		t.Fatalf("expected message %q for code %q, got %q", apierror.MessageForCode(expectedCode), expectedCode, response.Message)
	}

	if response.RequestID == "" {
		t.Fatal("expected requestId in error response")
	}
}

func decodeResponse(t *testing.T, recorder *httptest.ResponseRecorder, dst any) {
	t.Helper()

	if err := json.NewDecoder(recorder.Body).Decode(dst); err != nil {
		t.Fatalf("failed to decode response body: %v; body=%s", err, recorder.Body.String())
	}
}

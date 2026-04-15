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

	"korp/faturamento-service/internal/apierror"
	"korp/faturamento-service/internal/domain"
	"korp/faturamento-service/internal/handlers"
	"korp/faturamento-service/internal/httpmiddleware"
	"korp/faturamento-service/internal/service"

	"github.com/go-chi/chi/v5"
)

type fakeNotaFiscalService struct {
	createFn  func(context.Context, domain.CreateNotaFiscalInput) (domain.NotaFiscalDetalhe, error)
	listFn    func(context.Context) ([]domain.NotaFiscal, error)
	getFn     func(context.Context, string) (domain.NotaFiscalDetalhe, error)
	addFn     func(context.Context, string, domain.AddItensNotaFiscalInput) (domain.NotaFiscalDetalhe, error)
	printFn   func(context.Context, string) (domain.NotaFiscalDetalhe, error)
	printedID string
}

func (f *fakeNotaFiscalService) CreateNotaFiscal(ctx context.Context, input domain.CreateNotaFiscalInput) (domain.NotaFiscalDetalhe, error) {
	if f.createFn == nil {
		return domain.NotaFiscalDetalhe{}, errors.New("unexpected CreateNotaFiscal call")
	}
	return f.createFn(ctx, input)
}

func (f *fakeNotaFiscalService) ListNotasFiscais(ctx context.Context) ([]domain.NotaFiscal, error) {
	if f.listFn == nil {
		return nil, errors.New("unexpected ListNotasFiscais call")
	}
	return f.listFn(ctx)
}

func (f *fakeNotaFiscalService) GetNotaFiscalDetalhe(ctx context.Context, notaID string) (domain.NotaFiscalDetalhe, error) {
	if f.getFn == nil {
		return domain.NotaFiscalDetalhe{}, errors.New("unexpected GetNotaFiscalDetalhe call")
	}
	return f.getFn(ctx, notaID)
}

func (f *fakeNotaFiscalService) AddItensNotaFiscal(ctx context.Context, notaID string, input domain.AddItensNotaFiscalInput) (domain.NotaFiscalDetalhe, error) {
	if f.addFn == nil {
		return domain.NotaFiscalDetalhe{}, errors.New("unexpected AddItensNotaFiscal call")
	}
	return f.addFn(ctx, notaID, input)
}

func (f *fakeNotaFiscalService) ImprimirNotaFiscal(ctx context.Context, notaID string) (domain.NotaFiscalDetalhe, error) {
	f.printedID = notaID
	if f.printFn == nil {
		return domain.NotaFiscalDetalhe{}, errors.New("unexpected ImprimirNotaFiscal call")
	}
	return f.printFn(ctx, notaID)
}

func TestCreateNotaFiscalReturnsCreatedWithAbertaStatus(t *testing.T) {
	now := time.Date(2026, 4, 13, 10, 0, 0, 0, time.UTC)
	fake := &fakeNotaFiscalService{
		createFn: func(_ context.Context, input domain.CreateNotaFiscalInput) (domain.NotaFiscalDetalhe, error) {
			if len(input.Itens) != 1 || input.Itens[0].Quantidade != 2 {
				t.Fatalf("unexpected input: %#v", input)
			}
			return domain.NotaFiscalDetalhe{
				NotaFiscal: domain.NotaFiscal{
					ID:           "01900000-0000-7000-8000-000000000010",
					Numero:       1,
					Status:       domain.StatusNotaAberta,
					CriadoEm:     now,
					AtualizadoEm: now,
				},
				Itens: []domain.NotaFiscalItem{{
					ID:               "01900000-0000-7000-8000-000000000011",
					NotaFiscalID:     "01900000-0000-7000-8000-000000000010",
					ProdutoID:        input.Itens[0].ProdutoID,
					CodigoProduto:    input.Itens[0].CodigoProduto,
					DescricaoProduto: input.Itens[0].DescricaoProduto,
					Quantidade:       input.Itens[0].Quantidade,
					CriadoEm:         now,
				}},
			}, nil
		},
	}

	recorder := performFaturamentoRequest(handlers.NewNotaFiscalHandler(fake), http.MethodPost, "/api/notas-fiscais", `{
		"itens": [{
			"produtoId": "01900000-0000-7000-8000-000000000001",
			"codigoProduto": "P001",
			"descricaoProduto": "Produto teste",
			"quantidade": 2
		}]
	}`)

	if recorder.Code != http.StatusCreated {
		t.Fatalf("expected status %d, got %d: %s", http.StatusCreated, recorder.Code, recorder.Body.String())
	}

	var response domain.NotaFiscalDetalhe
	decodeFaturamentoResponse(t, recorder, &response)

	if response.NotaFiscal.ID == "" || response.NotaFiscal.Numero != 1 || response.NotaFiscal.Status != domain.StatusNotaAberta {
		t.Fatalf("unexpected response: %#v", response.NotaFiscal)
	}
	if len(response.Itens) != 1 {
		t.Fatalf("expected one item, got %d", len(response.Itens))
	}
}

func TestCreateNotaFiscalRejectsEmptyBody(t *testing.T) {
	fake := &fakeNotaFiscalService{}
	recorder := performFaturamentoRequest(handlers.NewNotaFiscalHandler(fake), http.MethodPost, "/api/notas-fiscais", "")

	assertFaturamentoAPIError(t, recorder, http.StatusBadRequest, "INVALID_JSON")
}

func TestCreateNotaFiscalRejectsMissingContentType(t *testing.T) {
	fake := &fakeNotaFiscalService{}
	recorder := performFaturamentoRequestWithContentType(handlers.NewNotaFiscalHandler(fake), http.MethodPost, "/api/notas-fiscais", `{"itens":[]}`, "")

	assertFaturamentoAPIError(t, recorder, http.StatusUnsupportedMediaType, "UNSUPPORTED_MEDIA_TYPE")
}

func TestCreateNotaFiscalRejectsNonJSONContentType(t *testing.T) {
	fake := &fakeNotaFiscalService{}
	recorder := performFaturamentoRequestWithContentType(handlers.NewNotaFiscalHandler(fake), http.MethodPost, "/api/notas-fiscais", `{"itens":[]}`, "text/plain")

	assertFaturamentoAPIError(t, recorder, http.StatusUnsupportedMediaType, "UNSUPPORTED_MEDIA_TYPE")
}

func TestCreateNotaFiscalMapsMissingItemsToValidationError(t *testing.T) {
	handler := handlers.NewNotaFiscalHandler(service.NewNotaFiscalService(nil, nil))

	recorder := performFaturamentoRequest(handler, http.MethodPost, "/api/notas-fiscais", `{"itens":[]}`)

	assertFaturamentoAPIError(t, recorder, http.StatusBadRequest, "VALIDATION_ERROR")
}

func TestCreateNotaFiscalMapsOverlongFieldsToValidationError(t *testing.T) {
	handler := handlers.NewNotaFiscalHandler(service.NewNotaFiscalService(nil, nil))

	tests := []struct {
		name string
		body string
	}{
		{
			name: "codigoProduto above max length",
			body: `{"itens":[{"produtoId":"01900000-0000-7000-8000-000000000001","codigoProduto":"` + strings.Repeat("C", domain.NotaFiscalItemCodigoProdutoMaxLength+1) + `","descricaoProduto":"Produto","quantidade":1}]}`,
		},
		{
			name: "descricaoProduto above max length",
			body: `{"itens":[{"produtoId":"01900000-0000-7000-8000-000000000001","codigoProduto":"P001","descricaoProduto":"` + strings.Repeat("D", domain.NotaFiscalItemDescricaoProdutoMaxLength+1) + `","quantidade":1}]}`,
		},
		{
			name: "unicode codigoProduto above max length",
			body: `{"itens":[{"produtoId":"01900000-0000-7000-8000-000000000001","codigoProduto":"` + strings.Repeat("ç", domain.NotaFiscalItemCodigoProdutoMaxLength+1) + `","descricaoProduto":"Produto","quantidade":1}]}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			recorder := performFaturamentoRequest(handler, http.MethodPost, "/api/notas-fiscais", tt.body)
			assertFaturamentoAPIError(t, recorder, http.StatusBadRequest, "VALIDATION_ERROR")
		})
	}
}

func TestAddItensNotaFiscalMapsOverlongFieldsToValidationError(t *testing.T) {
	handler := handlers.NewNotaFiscalHandler(service.NewNotaFiscalService(nil, nil))
	body := `{"itens":[{"produtoId":"01900000-0000-7000-8000-000000000001","codigoProduto":"` + strings.Repeat("C", domain.NotaFiscalItemCodigoProdutoMaxLength+1) + `","descricaoProduto":"Produto","quantidade":1}]}`

	recorder := performFaturamentoRequest(handler, http.MethodPost, "/api/notas-fiscais/01900000-0000-7000-8000-000000000010/itens", body)
	assertFaturamentoAPIError(t, recorder, http.StatusBadRequest, "VALIDATION_ERROR")
}

func TestCreateNotaFiscalRejectsItemWithZeroQuantity(t *testing.T) {
	handler := handlers.NewNotaFiscalHandler(service.NewNotaFiscalService(nil, nil))
	body := `{"itens":[{"produtoId":"01900000-0000-7000-8000-000000000001","codigoProduto":"P001","descricaoProduto":"Produto","quantidade":0}]}`

	recorder := performFaturamentoRequest(handler, http.MethodPost, "/api/notas-fiscais", body)
	assertFaturamentoAPIError(t, recorder, http.StatusBadRequest, "VALIDATION_ERROR")
}

func TestAddItensNotaFiscalRejectsItemWithZeroQuantity(t *testing.T) {
	handler := handlers.NewNotaFiscalHandler(service.NewNotaFiscalService(nil, nil))
	body := `{"itens":[{"produtoId":"01900000-0000-7000-8000-000000000001","codigoProduto":"P001","descricaoProduto":"Produto","quantidade":0}]}`

	recorder := performFaturamentoRequest(handler, http.MethodPost, "/api/notas-fiscais/01900000-0000-7000-8000-000000000010/itens", body)
	assertFaturamentoAPIError(t, recorder, http.StatusBadRequest, "VALIDATION_ERROR")
}

func TestImprimirNotaFiscalMapsStockFailureToBadGateway(t *testing.T) {
	fake := &fakeNotaFiscalService{
		printFn: func(_ context.Context, notaID string) (domain.NotaFiscalDetalhe, error) {
			if notaID != "01900000-0000-7000-8000-000000000010" {
				t.Fatalf("unexpected note id: %s", notaID)
			}
			return domain.NotaFiscalDetalhe{}, service.ErrStockServiceFailure
		},
	}

	recorder := performFaturamentoRequest(handlers.NewNotaFiscalHandler(fake), http.MethodPost, "/api/notas-fiscais/01900000-0000-7000-8000-000000000010/imprimir", "")

	assertFaturamentoAPIError(t, recorder, http.StatusBadGateway, "STOCK_SERVICE_FAILURE")
}

func TestImprimirNotaFiscalReturnsClosedNota(t *testing.T) {
	now := time.Date(2026, 4, 13, 10, 0, 0, 0, time.UTC)
	fake := &fakeNotaFiscalService{
		printFn: func(_ context.Context, notaID string) (domain.NotaFiscalDetalhe, error) {
			return domain.NotaFiscalDetalhe{
				NotaFiscal: domain.NotaFiscal{
					ID:           notaID,
					Numero:       1,
					Status:       domain.StatusNotaFechada,
					ImpressaEm:   &now,
					CriadoEm:     now,
					AtualizadoEm: now,
				},
			}, nil
		},
	}

	recorder := performFaturamentoRequest(handlers.NewNotaFiscalHandler(fake), http.MethodPost, "/api/notas-fiscais/01900000-0000-7000-8000-000000000010/imprimir", "")

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d: %s", http.StatusOK, recorder.Code, recorder.Body.String())
	}

	var response domain.NotaFiscalDetalhe
	decodeFaturamentoResponse(t, recorder, &response)

	if response.NotaFiscal.Status != domain.StatusNotaFechada || response.NotaFiscal.ImpressaEm == nil {
		t.Fatalf("expected closed printed note, got %#v", response.NotaFiscal)
	}
}

func performFaturamentoRequest(handler *handlers.NotaFiscalHandler, method, path, body string) *httptest.ResponseRecorder {
	return performFaturamentoRequestWithContentType(handler, method, path, body, "application/json")
}

func performFaturamentoRequestWithContentType(handler *handlers.NotaFiscalHandler, method, path, body, contentType string) *httptest.ResponseRecorder {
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

func assertFaturamentoAPIError(t *testing.T, recorder *httptest.ResponseRecorder, expectedStatus int, expectedCode string) {
	t.Helper()

	if recorder.Code != expectedStatus {
		t.Fatalf("expected status %d, got %d: %s", expectedStatus, recorder.Code, recorder.Body.String())
	}

	var response struct {
		Code      string `json:"code"`
		Message   string `json:"message"`
		RequestID string `json:"requestId"`
	}
	decodeFaturamentoResponse(t, recorder, &response)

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

func decodeFaturamentoResponse(t *testing.T, recorder *httptest.ResponseRecorder, dst any) {
	t.Helper()

	if err := json.NewDecoder(recorder.Body).Decode(dst); err != nil {
		t.Fatalf("failed to decode response body: %v; body=%s", err, recorder.Body.String())
	}
}

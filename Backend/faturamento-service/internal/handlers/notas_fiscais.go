package handlers

import (
	"context"
	"errors"
	"net/http"

	"korp/faturamento-service/internal/domain"
	"korp/faturamento-service/internal/service"

	"github.com/go-chi/chi/v5"
)

type NotaFiscalHandler struct {
	service NotaFiscalService
}

type NotaFiscalService interface {
	CreateNotaFiscal(ctx context.Context, input domain.CreateNotaFiscalInput) (domain.NotaFiscalDetalhe, error)
	ListNotasFiscais(ctx context.Context) ([]domain.NotaFiscal, error)
	GetNotaFiscalDetalhe(ctx context.Context, notaID string) (domain.NotaFiscalDetalhe, error)
	AddItensNotaFiscal(ctx context.Context, notaID string, input domain.AddItensNotaFiscalInput) (domain.NotaFiscalDetalhe, error)
	ImprimirNotaFiscal(ctx context.Context, notaID string) (domain.NotaFiscalDetalhe, error)
}

func NewNotaFiscalHandler(svc NotaFiscalService) *NotaFiscalHandler {
	return &NotaFiscalHandler{service: svc}
}

func (h *NotaFiscalHandler) RegisterRoutes(router chi.Router) {
	router.Post("/notas-fiscais", h.CreateNotaFiscal)
	router.Get("/notas-fiscais", h.ListNotasFiscais)
	router.Get("/notas-fiscais/{id}", h.GetNotaFiscalByID)
	router.Post("/notas-fiscais/{id}/itens", h.AddItensNotaFiscal)
	router.Post("/notas-fiscais/{id}/imprimir", h.ImprimirNotaFiscal)
}

func (h *NotaFiscalHandler) CreateNotaFiscal(w http.ResponseWriter, r *http.Request) {
	var input domain.CreateNotaFiscalInput
	if err := decodeJSON(w, r, &input); err != nil {
		if errors.Is(err, ErrUnsupportedMediaType) {
			writeAPIError(w, r, http.StatusUnsupportedMediaType, "UNSUPPORTED_MEDIA_TYPE")
			return
		}

		writeAPIError(w, r, http.StatusBadRequest, "INVALID_JSON")
		return
	}

	detalhe, err := h.service.CreateNotaFiscal(r.Context(), input)
	if err != nil {
		h.writeServiceError(w, r, err)
		return
	}

	writeJSON(w, http.StatusCreated, detalhe)
}

func (h *NotaFiscalHandler) ListNotasFiscais(w http.ResponseWriter, r *http.Request) {
	notas, err := h.service.ListNotasFiscais(r.Context())
	if err != nil {
		writeAPIError(w, r, http.StatusInternalServerError, "INTERNAL_ERROR")
		return
	}

	writeJSON(w, http.StatusOK, notas)
}

func (h *NotaFiscalHandler) GetNotaFiscalByID(w http.ResponseWriter, r *http.Request) {
	notaID := chi.URLParam(r, "id")
	detalhe, err := h.service.GetNotaFiscalDetalhe(r.Context(), notaID)
	if err != nil {
		h.writeServiceError(w, r, err)
		return
	}

	writeJSON(w, http.StatusOK, detalhe)
}

func (h *NotaFiscalHandler) AddItensNotaFiscal(w http.ResponseWriter, r *http.Request) {
	notaID := chi.URLParam(r, "id")

	var input domain.AddItensNotaFiscalInput
	if err := decodeJSON(w, r, &input); err != nil {
		if errors.Is(err, ErrUnsupportedMediaType) {
			writeAPIError(w, r, http.StatusUnsupportedMediaType, "UNSUPPORTED_MEDIA_TYPE")
			return
		}

		writeAPIError(w, r, http.StatusBadRequest, "INVALID_JSON")
		return
	}

	detalhe, err := h.service.AddItensNotaFiscal(r.Context(), notaID, input)
	if err != nil {
		h.writeServiceError(w, r, err)
		return
	}

	writeJSON(w, http.StatusCreated, detalhe)
}

func (h *NotaFiscalHandler) ImprimirNotaFiscal(w http.ResponseWriter, r *http.Request) {
	notaID := chi.URLParam(r, "id")
	detalhe, err := h.service.ImprimirNotaFiscal(r.Context(), notaID)
	if err != nil {
		h.writeServiceError(w, r, err)
		return
	}

	writeJSON(w, http.StatusOK, detalhe)
}

func (h *NotaFiscalHandler) writeServiceError(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, service.ErrValidation):
		writeAPIError(w, r, http.StatusBadRequest, "VALIDATION_ERROR")
	case errors.Is(err, service.ErrNotaNotFound):
		writeAPIError(w, r, http.StatusNotFound, "NOTA_NOT_FOUND")
	case errors.Is(err, service.ErrNotaNaoAberta):
		writeAPIError(w, r, http.StatusConflict, "NOTA_NAO_ABERTA")
	case errors.Is(err, service.ErrNotaSemItens):
		writeAPIError(w, r, http.StatusConflict, "NOTA_SEM_ITENS")
	case errors.Is(err, service.ErrSaldoInsuficiente):
		writeAPIError(w, r, http.StatusConflict, "SALDO_INSUFICIENTE")
	case errors.Is(err, service.ErrProdutoNotFound):
		writeAPIError(w, r, http.StatusNotFound, "PRODUTO_NOT_FOUND")
	case errors.Is(err, service.ErrStockServiceFailure):
		writeAPIError(w, r, http.StatusBadGateway, "STOCK_SERVICE_FAILURE")
	default:
		writeAPIError(w, r, http.StatusInternalServerError, "INTERNAL_ERROR")
	}
}

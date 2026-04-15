package handlers

import (
	"context"
	"errors"
	"net/http"

	"korp/estoque-service/internal/domain"
	"korp/estoque-service/internal/service"

	"github.com/go-chi/chi/v5"
)

type ProdutoHandler struct {
	service              ProdutoService
	simulateStockFailure bool
}

type ProdutoService interface {
	CreateProduto(ctx context.Context, input domain.UpsertProdutoInput) (domain.Produto, error)
	ListProdutos(ctx context.Context) ([]domain.Produto, error)
	GetProdutoByID(ctx context.Context, produtoID string) (domain.Produto, error)
	UpdateProduto(ctx context.Context, produtoID string, input domain.UpsertProdutoInput) (domain.Produto, error)
	BaixarEstoque(ctx context.Context, input domain.BaixarEstoqueInput) error
}

func NewProdutoHandler(svc ProdutoService, simulateStockFailure bool) *ProdutoHandler {
	return &ProdutoHandler{service: svc, simulateStockFailure: simulateStockFailure}
}

func (h *ProdutoHandler) RegisterRoutes(router chi.Router) {
	router.Post("/produtos", h.CreateProduto)
	router.Get("/produtos", h.ListProdutos)
	router.Get("/produtos/{id}", h.GetProdutoByID)
	router.Put("/produtos/{id}", h.UpdateProduto)
	router.Post("/estoque/baixar", h.BaixarEstoque)
}

func (h *ProdutoHandler) CreateProduto(w http.ResponseWriter, r *http.Request) {
	var input domain.UpsertProdutoInput
	if err := decodeJSON(w, r, &input); err != nil {
		if errors.Is(err, ErrUnsupportedMediaType) {
			writeAPIError(w, r, http.StatusUnsupportedMediaType, "UNSUPPORTED_MEDIA_TYPE")
			return
		}

		writeAPIError(w, r, http.StatusBadRequest, "INVALID_JSON")
		return
	}

	if input.Saldo <= 0 {
		writeAPIError(w, r, http.StatusBadRequest, "VALIDATION_ERROR")
		return
	}

	produto, err := h.service.CreateProduto(r.Context(), input)
	if err != nil {
		h.writeServiceError(w, r, err)
		return
	}

	writeJSON(w, http.StatusCreated, produto)
}

func (h *ProdutoHandler) ListProdutos(w http.ResponseWriter, r *http.Request) {
	produtos, err := h.service.ListProdutos(r.Context())
	if err != nil {
		writeAPIError(w, r, http.StatusInternalServerError, "INTERNAL_ERROR")
		return
	}

	writeJSON(w, http.StatusOK, produtos)
}

func (h *ProdutoHandler) GetProdutoByID(w http.ResponseWriter, r *http.Request) {
	produtoID := chi.URLParam(r, "id")
	produto, err := h.service.GetProdutoByID(r.Context(), produtoID)
	if err != nil {
		h.writeServiceError(w, r, err)
		return
	}

	writeJSON(w, http.StatusOK, produto)
}

func (h *ProdutoHandler) UpdateProduto(w http.ResponseWriter, r *http.Request) {
	produtoID := chi.URLParam(r, "id")

	var input domain.UpsertProdutoInput
	if err := decodeJSON(w, r, &input); err != nil {
		if errors.Is(err, ErrUnsupportedMediaType) {
			writeAPIError(w, r, http.StatusUnsupportedMediaType, "UNSUPPORTED_MEDIA_TYPE")
			return
		}

		writeAPIError(w, r, http.StatusBadRequest, "INVALID_JSON")
		return
	}

	produto, err := h.service.UpdateProduto(r.Context(), produtoID, input)
	if err != nil {
		h.writeServiceError(w, r, err)
		return
	}

	writeJSON(w, http.StatusOK, produto)
}

func (h *ProdutoHandler) BaixarEstoque(w http.ResponseWriter, r *http.Request) {
	if h.simulateStockFailure {
		writeAPIError(w, r, http.StatusServiceUnavailable, "STOCK_SERVICE_FAILURE")
		return
	}

	var input domain.BaixarEstoqueInput
	if err := decodeJSON(w, r, &input); err != nil {
		if errors.Is(err, ErrUnsupportedMediaType) {
			writeAPIError(w, r, http.StatusUnsupportedMediaType, "UNSUPPORTED_MEDIA_TYPE")
			return
		}

		writeAPIError(w, r, http.StatusBadRequest, "INVALID_JSON")
		return
	}

	if err := h.service.BaixarEstoque(r.Context(), input); err != nil {
		h.writeServiceError(w, r, err)
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *ProdutoHandler) writeServiceError(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, service.ErrValidation):
		writeAPIError(w, r, http.StatusBadRequest, "VALIDATION_ERROR")
	case errors.Is(err, service.ErrProdutoNotFound):
		writeAPIError(w, r, http.StatusNotFound, "PRODUTO_NOT_FOUND")
	case errors.Is(err, service.ErrCodigoDuplicado):
		writeAPIError(w, r, http.StatusConflict, "CODIGO_DUPLICADO")
	case errors.Is(err, service.ErrSaldoInsuficiente):
		writeAPIError(w, r, http.StatusConflict, "SALDO_INSUFICIENTE")
	default:
		writeAPIError(w, r, http.StatusInternalServerError, "INTERNAL_ERROR")
	}
}

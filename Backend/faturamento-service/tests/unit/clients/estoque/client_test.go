package estoque_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"korp/faturamento-service/internal/clients/estoque"
	"korp/faturamento-service/internal/domain"
)

func TestBaixarEstoqueSendsExpectedRequest(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Fatalf("expected POST, got %s", r.Method)
		}
		if r.URL.Path != "/api/estoque/baixar" {
			t.Fatalf("expected /api/estoque/baixar, got %s", r.URL.Path)
		}
		if r.Header.Get("Content-Type") != "application/json" {
			t.Fatalf("expected application/json, got %s", r.Header.Get("Content-Type"))
		}

		var body struct {
			Itens []domain.BaixaEstoqueItem `json:"itens"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatalf("failed to decode request body: %v", err)
		}
		if len(body.Itens) != 1 || body.Itens[0].Quantidade != 2 {
			t.Fatalf("unexpected body: %#v", body)
		}

		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	client := estoque.NewClient(server.URL, time.Second)

	err := client.BaixarEstoque(context.Background(), []domain.BaixaEstoqueItem{{
		ProdutoID:  "01900000-0000-7000-8000-000000000001",
		Quantidade: 2,
	}})
	if err != nil {
		t.Fatalf("expected success, got %v", err)
	}
}

func TestBaixarEstoquePreservesAPIErrorCode(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := json.Marshal(map[string]string{
			"code":      "SALDO_INSUFICIENTE",
			"message":   "Saldo insuficiente.",
			"requestId": "01900000-0000-7000-8000-000000000999",
		})
		if err != nil {
			t.Fatalf("failed to marshal response body: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusConflict)
		_, _ = w.Write(body)
	}))
	defer server.Close()

	client := estoque.NewClient(server.URL, time.Second)

	err := client.BaixarEstoque(context.Background(), []domain.BaixaEstoqueItem{{
		ProdutoID:  "01900000-0000-7000-8000-000000000001",
		Quantidade: 2,
	}})

	if err == nil {
		t.Fatal("expected API error")
	}
	if !estoque.IsAPIErrorCode(err, "SALDO_INSUFICIENTE") {
		t.Fatalf("expected SALDO_INSUFICIENTE API error, got %v", err)
	}
}

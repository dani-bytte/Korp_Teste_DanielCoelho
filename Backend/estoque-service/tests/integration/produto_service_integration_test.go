package integration_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"korp/estoque-service/internal/domain"
	"korp/estoque-service/internal/handlers"
	"korp/estoque-service/internal/httpmiddleware"
	servicepkg "korp/estoque-service/internal/service"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
)

func TestBaixarEstoqueSuccess(t *testing.T) {
	ctx := context.Background()
	db := newTestPool(t)
	truncateProdutos(t, db)

	svc := servicepkg.NewProdutoService(db)
	produto := createProduto(t, ctx, svc, 5)

	err := svc.BaixarEstoque(ctx, domain.BaixarEstoqueInput{
		Itens: []domain.BaixaEstoqueItem{{
			ProdutoID:  produto.ID,
			Quantidade: 2,
		}},
	})
	if err != nil {
		t.Fatalf("BaixarEstoque returned error: %v", err)
	}

	updated, err := svc.GetProdutoByID(ctx, produto.ID)
	if err != nil {
		t.Fatalf("GetProdutoByID returned error: %v", err)
	}

	if updated.Saldo != 3 {
		t.Fatalf("expected saldo 3, got %d", updated.Saldo)
	}
}

func TestBaixarEstoqueRollbackOnInsufficient(t *testing.T) {
	ctx := context.Background()
	db := newTestPool(t)
	truncateProdutos(t, db)

	svc := servicepkg.NewProdutoService(db)
	produtoA := createProduto(t, ctx, svc, 5)
	produtoB := createProduto(t, ctx, svc, 1)

	err := svc.BaixarEstoque(ctx, domain.BaixarEstoqueInput{
		Itens: []domain.BaixaEstoqueItem{
			{ProdutoID: produtoA.ID, Quantidade: 2},
			{ProdutoID: produtoB.ID, Quantidade: 2},
		},
	})
	if !errors.Is(err, servicepkg.ErrSaldoInsuficiente) {
		t.Fatalf("expected ErrSaldoInsuficiente, got %v", err)
	}

	updatedA, err := svc.GetProdutoByID(ctx, produtoA.ID)
	if err != nil {
		t.Fatalf("GetProdutoByID produtoA returned error: %v", err)
	}

	updatedB, err := svc.GetProdutoByID(ctx, produtoB.ID)
	if err != nil {
		t.Fatalf("GetProdutoByID produtoB returned error: %v", err)
	}

	if updatedA.Saldo != 5 {
		t.Fatalf("expected produtoA saldo 5 after rollback, got %d", updatedA.Saldo)
	}

	if updatedB.Saldo != 1 {
		t.Fatalf("expected produtoB saldo 1 after rollback, got %d", updatedB.Saldo)
	}
}

func TestBaixarEstoqueProdutoNotFound(t *testing.T) {
	ctx := context.Background()
	db := newTestPool(t)
	truncateProdutos(t, db)

	svc := servicepkg.NewProdutoService(db)

	err := svc.BaixarEstoque(ctx, domain.BaixarEstoqueInput{
		Itens: []domain.BaixaEstoqueItem{{
			ProdutoID:  "01900000-0000-7000-8000-000000000099",
			Quantidade: 1,
		}},
	})
	if !errors.Is(err, servicepkg.ErrProdutoNotFound) {
		t.Fatalf("expected ErrProdutoNotFound, got %v", err)
	}
}

func TestUpdateProdutoSuccess(t *testing.T) {
	ctx := context.Background()
	db := newTestPool(t)
	truncateProdutos(t, db)

	svc := servicepkg.NewProdutoService(db)
	produto := createProduto(t, ctx, svc, 5)

	updated, err := svc.UpdateProduto(ctx, produto.ID, domain.UpsertProdutoInput{
		Codigo:    "COD-ATUALIZADO",
		Descricao: "Produto Atualizado",
		Saldo:     8,
	})
	if err != nil {
		t.Fatalf("UpdateProduto returned error: %v", err)
	}

	if updated.Codigo != "COD-ATUALIZADO" || updated.Descricao != "Produto Atualizado" || updated.Saldo != 8 {
		t.Fatalf("unexpected updated product: %#v", updated)
	}

	persisted, err := svc.GetProdutoByID(ctx, produto.ID)
	if err != nil {
		t.Fatalf("GetProdutoByID returned error: %v", err)
	}

	if persisted.Codigo != updated.Codigo || persisted.Descricao != updated.Descricao || persisted.Saldo != updated.Saldo {
		t.Fatalf("expected persisted product %#v, got %#v", updated, persisted)
	}
}

func TestCreateProdutoHTTPRejectsOverlongCodigoWithoutPersisting(t *testing.T) {
	ctx := context.Background()
	db := newTestPool(t)
	truncateProdutos(t, db)

	svc := servicepkg.NewProdutoService(db)
	handler := handlers.NewProdutoHandler(svc, false)
	router := chi.NewRouter()
	router.Use(httpmiddleware.RequestID)
	router.Route("/api", handler.RegisterRoutes)

	body := bytes.NewBufferString(`{"codigo":"` + strings.Repeat("ç", domain.ProdutoCodigoMaxLength+1) + `","descricao":"Produto teste","saldo":1}`)
	req := httptest.NewRequest(http.MethodPost, "/api/produtos", body)
	req.Header.Set("Content-Type", "application/json")
	res := httptest.NewRecorder()

	router.ServeHTTP(res, req)

	if res.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d: %s", http.StatusBadRequest, res.Code, res.Body.String())
	}

	var apiErr struct {
		Code string `json:"code"`
	}
	if err := json.NewDecoder(res.Body).Decode(&apiErr); err != nil {
		t.Fatalf("failed to decode API error: %v", err)
	}
	if apiErr.Code != "VALIDATION_ERROR" {
		t.Fatalf("expected VALIDATION_ERROR, got %q", apiErr.Code)
	}

	produtos, err := svc.ListProdutos(ctx)
	if err != nil {
		t.Fatalf("ListProdutos returned error: %v", err)
	}
	if len(produtos) != 0 {
		t.Fatalf("expected no persisted products, got %d", len(produtos))
	}
}

func newTestPool(t *testing.T) *pgxpool.Pool {
	t.Helper()

	if os.Getenv("RUN_INTEGRATION") != "1" {
		t.Skip("integration tests disabled; set RUN_INTEGRATION=1")
	}

	_, filename, _, _ := runtime.Caller(0)
	rootEnv := filepath.Join(filepath.Dir(filename), "..", "..", "..", ".env")
	_ = godotenv.Load(".env", "../.env", "../../.env", "../../../.env", rootEnv)
	dsn := os.Getenv("ESTOQUE_DB_DSN")
	if dsn == "" {
		dsn = "postgres://korp:korp@localhost:5432/estoque_db?sslmode=disable"
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	t.Cleanup(cancel)

	db, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatalf("pgxpool.New failed: %v", err)
	}

	t.Cleanup(db.Close)

	if err := db.Ping(ctx); err != nil {
		t.Fatalf("integration db unavailable: %v", err)
	}

	return db
}

func truncateProdutos(t *testing.T, db *pgxpool.Pool) {
	t.Helper()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if _, err := db.Exec(ctx, "TRUNCATE TABLE produtos"); err != nil {
		t.Fatalf("failed to truncate produtos: %v", err)
	}
}

func createProduto(t *testing.T, ctx context.Context, svc *servicepkg.ProdutoService, saldo int32) domain.Produto {
	t.Helper()

	input := domain.UpsertProdutoInput{
		Codigo:    fmt.Sprintf("COD-%d", time.Now().UnixNano()),
		Descricao: "Produto Teste",
		Saldo:     saldo,
	}

	produto, err := svc.CreateProduto(ctx, input)
	if err != nil {
		t.Fatalf("CreateProduto failed: %v", err)
	}

	return produto
}

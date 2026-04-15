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
	"sync"
	"testing"
	"time"

	stockclient "korp/faturamento-service/internal/clients/estoque"
	"korp/faturamento-service/internal/config"
	"korp/faturamento-service/internal/domain"
	"korp/faturamento-service/internal/handlers"
	serverpkg "korp/faturamento-service/internal/server"
	servicepkg "korp/faturamento-service/internal/service"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
)

type mockEstoqueClient struct {
	err   error
	delay time.Duration

	mu    sync.Mutex
	calls int
}

func (m *mockEstoqueClient) BaixarEstoque(_ context.Context, _ []domain.BaixaEstoqueItem) error {
	m.mu.Lock()
	m.calls++
	m.mu.Unlock()

	if m.delay > 0 {
		time.Sleep(m.delay)
	}

	return m.err
}

func (m *mockEstoqueClient) Calls() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.calls
}

func TestImprimirNotaFiscalSuccess(t *testing.T) {
	ctx := context.Background()
	db := newTestPool(t)
	truncateNotas(t, db)

	svc := servicepkg.NewNotaFiscalService(db, &mockEstoqueClient{})
	detalhe := createNotaComItem(t, ctx, svc, 2)

	impressa, err := svc.ImprimirNotaFiscal(ctx, detalhe.NotaFiscal.ID)
	if err != nil {
		t.Fatalf("ImprimirNotaFiscal returned error: %v", err)
	}

	if impressa.NotaFiscal.Status != domain.StatusNotaFechada {
		t.Fatalf("expected status FECHADA, got %s", impressa.NotaFiscal.Status)
	}

	if impressa.NotaFiscal.ImpressaEm == nil {
		t.Fatal("expected impressa_em to be set")
	}
}

func TestImprimirNotaFiscalSaldoInsuficienteKeepsOpen(t *testing.T) {
	ctx := context.Background()
	db := newTestPool(t)
	truncateNotas(t, db)

	svc := servicepkg.NewNotaFiscalService(db, &mockEstoqueClient{err: &stockclient.APIError{
		StatusCode: 409,
		Code:       "SALDO_INSUFICIENTE",
		Message:    "Saldo insuficiente",
	}})

	detalhe := createNotaComItem(t, ctx, svc, 2)

	_, err := svc.ImprimirNotaFiscal(ctx, detalhe.NotaFiscal.ID)
	if !errors.Is(err, servicepkg.ErrSaldoInsuficiente) {
		t.Fatalf("expected ErrSaldoInsuficiente, got %v", err)
	}

	updated, err := svc.GetNotaFiscalDetalhe(ctx, detalhe.NotaFiscal.ID)
	if err != nil {
		t.Fatalf("GetNotaFiscalDetalhe returned error: %v", err)
	}

	if updated.NotaFiscal.Status != domain.StatusNotaAberta {
		t.Fatalf("expected status ABERTA after stock failure, got %s", updated.NotaFiscal.Status)
	}
}

func TestImprimirNotaFiscalStockFailureKeepsOpen(t *testing.T) {
	ctx := context.Background()
	db := newTestPool(t)
	truncateNotas(t, db)

	svc := servicepkg.NewNotaFiscalService(db, &mockEstoqueClient{err: &stockclient.APIError{
		StatusCode: http.StatusServiceUnavailable,
		Code:       "STOCK_SERVICE_FAILURE",
		Message:    "Servico indisponivel",
	}})

	detalhe := createNotaComItem(t, ctx, svc, 2)

	_, err := svc.ImprimirNotaFiscal(ctx, detalhe.NotaFiscal.ID)
	if !errors.Is(err, servicepkg.ErrStockServiceFailure) {
		t.Fatalf("expected ErrStockServiceFailure, got %v", err)
	}

	updated, err := svc.GetNotaFiscalDetalhe(ctx, detalhe.NotaFiscal.ID)
	if err != nil {
		t.Fatalf("GetNotaFiscalDetalhe returned error: %v", err)
	}

	if updated.NotaFiscal.Status != domain.StatusNotaAberta {
		t.Fatalf("expected status ABERTA after stock service failure, got %s", updated.NotaFiscal.Status)
	}
}

func TestImprimirNotaFiscalConcurrentOnlyCallsStockOnce(t *testing.T) {
	ctx := context.Background()
	db := newTestPool(t)
	truncateNotas(t, db)

	estoque := &mockEstoqueClient{delay: 120 * time.Millisecond}
	svc := servicepkg.NewNotaFiscalService(db, estoque)
	detalhe := createNotaComItem(t, ctx, svc, 2)

	start := make(chan struct{})
	resultCh := make(chan error, 2)

	for i := 0; i < 2; i++ {
		go func() {
			<-start
			_, err := svc.ImprimirNotaFiscal(ctx, detalhe.NotaFiscal.ID)
			resultCh <- err
		}()
	}

	close(start)
	errA := <-resultCh
	errB := <-resultCh

	if estoque.Calls() != 1 {
		t.Fatalf("expected stock client to be called once, got %d", estoque.Calls())
	}

	successes := 0
	notOpenErrors := 0
	for _, err := range []error{errA, errB} {
		switch {
		case err == nil:
			successes++
		case errors.Is(err, servicepkg.ErrNotaNaoAberta):
			notOpenErrors++
		default:
			t.Fatalf("unexpected concurrent print error: %v", err)
		}
	}

	if successes != 1 || notOpenErrors != 1 {
		t.Fatalf("expected one success and one ErrNotaNaoAberta, got successes=%d notOpen=%d", successes, notOpenErrors)
	}
}

func TestImprimirNotaFiscalSemItensReturnsErrorAndKeepsOpen(t *testing.T) {
	ctx := context.Background()
	db := newTestPool(t)
	truncateNotas(t, db)

	svc := servicepkg.NewNotaFiscalService(db, &mockEstoqueClient{})
	notaID := createNotaSemItens(t, ctx, db)

	_, err := svc.ImprimirNotaFiscal(ctx, notaID)
	if !errors.Is(err, servicepkg.ErrNotaSemItens) {
		t.Fatalf("expected ErrNotaSemItens, got %v", err)
	}

	updated, err := svc.GetNotaFiscalDetalhe(ctx, notaID)
	if err != nil {
		t.Fatalf("GetNotaFiscalDetalhe returned error: %v", err)
	}

	if updated.NotaFiscal.Status != domain.StatusNotaAberta {
		t.Fatalf("expected status ABERTA after empty print attempt, got %s", updated.NotaFiscal.Status)
	}
}

func TestAddItensNotaFiscalRejectsClosedNota(t *testing.T) {
	ctx := context.Background()
	db := newTestPool(t)
	truncateNotas(t, db)

	svc := servicepkg.NewNotaFiscalService(db, &mockEstoqueClient{})
	detalhe := createNotaComItem(t, ctx, svc, 2)

	_, err := svc.ImprimirNotaFiscal(ctx, detalhe.NotaFiscal.ID)
	if err != nil {
		t.Fatalf("ImprimirNotaFiscal returned error: %v", err)
	}

	_, err = svc.AddItensNotaFiscal(ctx, detalhe.NotaFiscal.ID, domain.AddItensNotaFiscalInput{
		Itens: []domain.NotaFiscalItemInput{{
			ProdutoID:        uuid.NewString(),
			CodigoProduto:    "P002",
			DescricaoProduto: "Produto adicional",
			Quantidade:       1,
		}},
	})
	if !errors.Is(err, servicepkg.ErrNotaNaoAberta) {
		t.Fatalf("expected ErrNotaNaoAberta, got %v", err)
	}
}

func TestCreateNotaFiscalHTTPIntegrationPersistsWithRealDB(t *testing.T) {
	ctx := context.Background()
	db := newTestPool(t)
	truncateNotas(t, db)

	svc := servicepkg.NewNotaFiscalService(db, &mockEstoqueClient{})
	handler := handlers.NewNotaFiscalHandler(svc)
	router := serverpkg.NewRouter(config.Config{
		ServiceName:              "faturamento-service",
		AllowedOrigins:           []string{"http://localhost:4200"},
		RateLimitRequests:        100,
		RateLimitWindow:          time.Minute,
		ErrorResponseMinDuration: time.Millisecond,
	}, handler)

	body := bytes.NewBufferString(fmt.Sprintf(`{"itens":[{"produtoId":"%s","codigoProduto":"P001","descricaoProduto":"Produto Teste","quantidade":2}]}`, uuid.NewString()))
	req := httptest.NewRequest(http.MethodPost, "/api/notas-fiscais", body)
	req.Header.Set("Content-Type", "application/json")
	res := httptest.NewRecorder()

	router.ServeHTTP(res, req)

	if res.Code != http.StatusCreated {
		t.Fatalf("expected status %d, got %d: %s", http.StatusCreated, res.Code, res.Body.String())
	}

	var created domain.NotaFiscalDetalhe
	if err := json.NewDecoder(res.Body).Decode(&created); err != nil {
		t.Fatalf("failed to decode create response: %v", err)
	}

	if created.NotaFiscal.ID == "" {
		t.Fatal("expected notaFiscal.id to be generated")
	}
	if created.NotaFiscal.Numero <= 0 {
		t.Fatalf("expected numero > 0, got %d", created.NotaFiscal.Numero)
	}
	if created.NotaFiscal.Status != domain.StatusNotaAberta {
		t.Fatalf("expected status ABERTA, got %s", created.NotaFiscal.Status)
	}

	persisted, err := svc.GetNotaFiscalDetalhe(ctx, created.NotaFiscal.ID)
	if err != nil {
		t.Fatalf("GetNotaFiscalDetalhe failed after create: %v", err)
	}
	if persisted.NotaFiscal.ID != created.NotaFiscal.ID {
		t.Fatalf("expected persisted ID %s, got %s", created.NotaFiscal.ID, persisted.NotaFiscal.ID)
	}
}

func TestCreateNotaFiscalHTTPRejectsOverlongCodigoProdutoWithoutPersisting(t *testing.T) {
	ctx := context.Background()
	db := newTestPool(t)
	truncateNotas(t, db)

	svc := servicepkg.NewNotaFiscalService(db, &mockEstoqueClient{})
	handler := handlers.NewNotaFiscalHandler(svc)
	router := serverpkg.NewRouter(config.Config{
		ServiceName:              "faturamento-service",
		AllowedOrigins:           []string{"http://localhost:4200"},
		RateLimitRequests:        100,
		RateLimitWindow:          time.Minute,
		ErrorResponseMinDuration: time.Millisecond,
	}, handler)

	body := bytes.NewBufferString(fmt.Sprintf(`{"itens":[{"produtoId":"%s","codigoProduto":"%s","descricaoProduto":"Produto Teste","quantidade":2}]}`,
		uuid.NewString(),
		strings.Repeat("ç", domain.NotaFiscalItemCodigoProdutoMaxLength+1),
	))
	req := httptest.NewRequest(http.MethodPost, "/api/notas-fiscais", body)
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

	notas, err := svc.ListNotasFiscais(ctx)
	if err != nil {
		t.Fatalf("ListNotasFiscais failed: %v", err)
	}
	if len(notas) != 0 {
		t.Fatalf("expected no persisted notas, got %d", len(notas))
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
	dsn := os.Getenv("FATURAMENTO_DB_DSN")
	if dsn == "" {
		dsn = "postgres://korp:korp@localhost:5432/faturamento_db?sslmode=disable"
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

func truncateNotas(t *testing.T, db *pgxpool.Pool) {
	t.Helper()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if _, err := db.Exec(ctx, "TRUNCATE TABLE notas_fiscais_itens, notas_fiscais"); err != nil {
		t.Fatalf("failed to truncate notas tables: %v", err)
	}
}

func createNotaComItem(t *testing.T, ctx context.Context, svc *servicepkg.NotaFiscalService, quantidade int32) domain.NotaFiscalDetalhe {
	t.Helper()

	input := domain.CreateNotaFiscalInput{
		Itens: []domain.NotaFiscalItemInput{{
			ProdutoID:        uuid.NewString(),
			CodigoProduto:    fmt.Sprintf("COD-%d", time.Now().UnixNano()),
			DescricaoProduto: "Produto Teste",
			Quantidade:       quantidade,
		}},
	}

	detalhe, err := svc.CreateNotaFiscal(ctx, input)
	if err != nil {
		t.Fatalf("CreateNotaFiscal failed: %v", err)
	}

	return detalhe
}

func createNotaSemItens(t *testing.T, ctx context.Context, db *pgxpool.Pool) string {
	t.Helper()

	var notaID string
	if err := db.QueryRow(ctx, "INSERT INTO notas_fiscais DEFAULT VALUES RETURNING id").Scan(&notaID); err != nil {
		t.Fatalf("failed to create nota sem itens: %v", err)
	}

	return notaID
}

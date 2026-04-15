package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	stockclient "korp/faturamento-service/internal/clients/estoque"
	"korp/faturamento-service/internal/domain"
	"korp/faturamento-service/internal/repository/sqlc"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrValidation          = errors.New("validation error")
	ErrNotaNotFound        = errors.New("nota fiscal not found")
	ErrNotaNaoAberta       = errors.New("nota fiscal nao aberta")
	ErrNotaSemItens        = errors.New("nota fiscal sem itens")
	ErrProdutoNotFound     = errors.New("produto not found")
	ErrSaldoInsuficiente   = errors.New("saldo insuficiente")
	ErrStockServiceFailure = errors.New("stock service failure")
)

type EstoqueClient interface {
	BaixarEstoque(ctx context.Context, itens []domain.BaixaEstoqueItem) error
}

type NotaFiscalService struct {
	db            *pgxpool.Pool
	queries       *sqlc.Queries
	estoqueClient EstoqueClient
}

func NewNotaFiscalService(db *pgxpool.Pool, estoqueClient EstoqueClient) *NotaFiscalService {
	return &NotaFiscalService{
		db:            db,
		queries:       sqlc.New(db),
		estoqueClient: estoqueClient,
	}
}

func (s *NotaFiscalService) CreateNotaFiscal(ctx context.Context, input domain.CreateNotaFiscalInput) (domain.NotaFiscalDetalhe, error) {
	if err := validateItens(input.Itens, true); err != nil {
		return domain.NotaFiscalDetalhe{}, err
	}

	tx, err := s.db.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return domain.NotaFiscalDetalhe{}, err
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()

	qtx := s.queries.WithTx(tx)

	nota, err := qtx.CreateNotaFiscal(ctx)
	if err != nil {
		return domain.NotaFiscalDetalhe{}, err
	}

	createdItems := make([]sqlc.NotasFiscaisItens, 0, len(input.Itens))
	for _, item := range input.Itens {
		parsedProdutoID, parseErr := parseUUID(item.ProdutoID)
		if parseErr != nil {
			return domain.NotaFiscalDetalhe{}, fmt.Errorf("%w: produtoId invalido", ErrValidation)
		}

		createdItem, createErr := qtx.CreateNotaFiscalItem(ctx, sqlc.CreateNotaFiscalItemParams{
			NotaFiscalID:     nota.ID,
			ProdutoID:        parsedProdutoID,
			CodigoProduto:    strings.TrimSpace(item.CodigoProduto),
			DescricaoProduto: strings.TrimSpace(item.DescricaoProduto),
			Quantidade:       item.Quantidade,
		})
		if createErr != nil {
			return domain.NotaFiscalDetalhe{}, createErr
		}

		createdItems = append(createdItems, createdItem)
	}

	if err := tx.Commit(ctx); err != nil {
		return domain.NotaFiscalDetalhe{}, err
	}

	return domain.NotaFiscalDetalhe{
		NotaFiscal: mapNotaFiscal(nota),
		Itens:      mapItens(createdItems),
	}, nil
}

func (s *NotaFiscalService) ListNotasFiscais(ctx context.Context) ([]domain.NotaFiscal, error) {
	notas, err := s.queries.ListNotasFiscais(ctx)
	if err != nil {
		return nil, err
	}

	result := make([]domain.NotaFiscal, 0, len(notas))
	for _, nota := range notas {
		result = append(result, mapNotaFiscal(nota))
	}

	return result, nil
}

func (s *NotaFiscalService) GetNotaFiscalDetalhe(ctx context.Context, notaID string) (domain.NotaFiscalDetalhe, error) {
	parsedNotaID, err := parseUUID(notaID)
	if err != nil {
		return domain.NotaFiscalDetalhe{}, fmt.Errorf("%w: id invalido", ErrValidation)
	}

	nota, err := s.queries.GetNotaFiscalByID(ctx, parsedNotaID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.NotaFiscalDetalhe{}, ErrNotaNotFound
		}
		return domain.NotaFiscalDetalhe{}, err
	}

	itens, err := s.queries.ListItensByNotaFiscalID(ctx, parsedNotaID)
	if err != nil {
		return domain.NotaFiscalDetalhe{}, err
	}

	return domain.NotaFiscalDetalhe{
		NotaFiscal: mapNotaFiscal(nota),
		Itens:      mapItens(itens),
	}, nil
}

func (s *NotaFiscalService) AddItensNotaFiscal(ctx context.Context, notaID string, input domain.AddItensNotaFiscalInput) (domain.NotaFiscalDetalhe, error) {
	if err := validateItens(input.Itens, true); err != nil {
		return domain.NotaFiscalDetalhe{}, err
	}

	parsedNotaID, err := parseUUID(notaID)
	if err != nil {
		return domain.NotaFiscalDetalhe{}, fmt.Errorf("%w: id invalido", ErrValidation)
	}

	tx, err := s.db.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return domain.NotaFiscalDetalhe{}, err
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()

	qtx := s.queries.WithTx(tx)

	nota, err := qtx.GetNotaFiscalByIDForUpdate(ctx, parsedNotaID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.NotaFiscalDetalhe{}, ErrNotaNotFound
		}
		return domain.NotaFiscalDetalhe{}, err
	}

	if strings.TrimSpace(nota.Status) != string(domain.StatusNotaAberta) {
		return domain.NotaFiscalDetalhe{}, ErrNotaNaoAberta
	}

	for _, item := range input.Itens {
		parsedProdutoID, parseErr := parseUUID(item.ProdutoID)
		if parseErr != nil {
			return domain.NotaFiscalDetalhe{}, fmt.Errorf("%w: produtoId invalido", ErrValidation)
		}

		_, createErr := qtx.CreateNotaFiscalItem(ctx, sqlc.CreateNotaFiscalItemParams{
			NotaFiscalID:     parsedNotaID,
			ProdutoID:        parsedProdutoID,
			CodigoProduto:    strings.TrimSpace(item.CodigoProduto),
			DescricaoProduto: strings.TrimSpace(item.DescricaoProduto),
			Quantidade:       item.Quantidade,
		})
		if createErr != nil {
			return domain.NotaFiscalDetalhe{}, createErr
		}
	}

	itens, err := qtx.ListItensByNotaFiscalID(ctx, parsedNotaID)
	if err != nil {
		return domain.NotaFiscalDetalhe{}, err
	}

	if err := tx.Commit(ctx); err != nil {
		return domain.NotaFiscalDetalhe{}, err
	}

	return domain.NotaFiscalDetalhe{
		NotaFiscal: mapNotaFiscal(nota),
		Itens:      mapItens(itens),
	}, nil
}

func (s *NotaFiscalService) ImprimirNotaFiscal(ctx context.Context, notaID string) (domain.NotaFiscalDetalhe, error) {
	parsedNotaID, err := parseUUID(notaID)
	if err != nil {
		return domain.NotaFiscalDetalhe{}, fmt.Errorf("%w: id invalido", ErrValidation)
	}

	tx, err := s.db.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return domain.NotaFiscalDetalhe{}, err
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()

	qtx := s.queries.WithTx(tx)

	nota, err := qtx.GetNotaFiscalByIDForUpdate(ctx, parsedNotaID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.NotaFiscalDetalhe{}, ErrNotaNotFound
		}
		return domain.NotaFiscalDetalhe{}, err
	}

	if strings.TrimSpace(nota.Status) != string(domain.StatusNotaAberta) {
		return domain.NotaFiscalDetalhe{}, ErrNotaNaoAberta
	}

	itens, err := qtx.ListItensByNotaFiscalID(ctx, parsedNotaID)
	if err != nil {
		return domain.NotaFiscalDetalhe{}, err
	}

	if len(itens) == 0 {
		return domain.NotaFiscalDetalhe{}, ErrNotaSemItens
	}

	estoqueItens := make([]domain.BaixaEstoqueItem, 0, len(itens))
	for _, item := range itens {
		estoqueItens = append(estoqueItens, domain.BaixaEstoqueItem{
			ProdutoID:  uuidToString(item.ProdutoID),
			Quantidade: item.Quantidade,
		})
	}

	if s.estoqueClient == nil {
		return domain.NotaFiscalDetalhe{}, ErrStockServiceFailure
	}

	if err := s.estoqueClient.BaixarEstoque(ctx, estoqueItens); err != nil {
		if stockclient.IsAPIErrorCode(err, "SALDO_INSUFICIENTE") {
			return domain.NotaFiscalDetalhe{}, ErrSaldoInsuficiente
		}

		if stockclient.IsAPIErrorCode(err, "PRODUTO_NOT_FOUND") {
			return domain.NotaFiscalDetalhe{}, ErrProdutoNotFound
		}

		return domain.NotaFiscalDetalhe{}, fmt.Errorf("%w: %v", ErrStockServiceFailure, err)
	}

	rowsAffected, err := qtx.FecharNotaFiscal(ctx, parsedNotaID)
	if err != nil {
		return domain.NotaFiscalDetalhe{}, err
	}
	if rowsAffected == 0 {
		return domain.NotaFiscalDetalhe{}, ErrNotaNaoAberta
	}

	if err := tx.Commit(ctx); err != nil {
		return domain.NotaFiscalDetalhe{}, err
	}

	return s.GetNotaFiscalDetalhe(ctx, notaID)
}

func validateItens(itens []domain.NotaFiscalItemInput, mustContainAtLeastOne bool) error {
	if mustContainAtLeastOne && len(itens) == 0 {
		return fmt.Errorf("%w: informe ao menos um item", ErrValidation)
	}

	for _, item := range itens {
		if strings.TrimSpace(item.ProdutoID) == "" {
			return fmt.Errorf("%w: produtoId obrigatorio", ErrValidation)
		}

		codigoProduto := strings.TrimSpace(item.CodigoProduto)
		if codigoProduto == "" {
			return fmt.Errorf("%w: codigoProduto obrigatorio", ErrValidation)
		}
		if utf8.RuneCountInString(codigoProduto) > domain.NotaFiscalItemCodigoProdutoMaxLength {
			return fmt.Errorf("%w: codigoProduto deve ter no maximo %d caracteres", ErrValidation, domain.NotaFiscalItemCodigoProdutoMaxLength)
		}

		descricaoProduto := strings.TrimSpace(item.DescricaoProduto)
		if descricaoProduto == "" {
			return fmt.Errorf("%w: descricaoProduto obrigatorio", ErrValidation)
		}
		if utf8.RuneCountInString(descricaoProduto) > domain.NotaFiscalItemDescricaoProdutoMaxLength {
			return fmt.Errorf("%w: descricaoProduto deve ter no maximo %d caracteres", ErrValidation, domain.NotaFiscalItemDescricaoProdutoMaxLength)
		}

		if item.Quantidade <= 0 {
			return fmt.Errorf("%w: quantidade deve ser maior que zero", ErrValidation)
		}
	}

	return nil
}

func mapNotaFiscal(model sqlc.NotasFiscais) domain.NotaFiscal {
	var impressaEm *time.Time
	if model.ImpressaEm.Valid {
		value := model.ImpressaEm.Time
		impressaEm = &value
	}

	return domain.NotaFiscal{
		ID:           uuidToString(model.ID),
		Numero:       model.Numero,
		Status:       domain.StatusNotaFiscal(model.Status),
		ImpressaEm:   impressaEm,
		CriadoEm:     model.CriadoEm.Time,
		AtualizadoEm: model.AtualizadoEm.Time,
	}
}

func mapItens(models []sqlc.NotasFiscaisItens) []domain.NotaFiscalItem {
	result := make([]domain.NotaFiscalItem, 0, len(models))
	for _, model := range models {
		result = append(result, domain.NotaFiscalItem{
			ID:               uuidToString(model.ID),
			NotaFiscalID:     uuidToString(model.NotaFiscalID),
			ProdutoID:        uuidToString(model.ProdutoID),
			CodigoProduto:    model.CodigoProduto,
			DescricaoProduto: model.DescricaoProduto,
			Quantidade:       model.Quantidade,
			CriadoEm:         model.CriadoEm.Time,
		})
	}

	return result
}

func parseUUID(raw string) (pgtype.UUID, error) {
	var result pgtype.UUID
	if err := result.Scan(strings.TrimSpace(raw)); err != nil {
		return pgtype.UUID{}, err
	}

	if !result.Valid {
		return pgtype.UUID{}, errors.New("invalid uuid")
	}

	return result, nil
}

func uuidToString(id pgtype.UUID) string {
	if !id.Valid {
		return ""
	}

	return id.String()
}

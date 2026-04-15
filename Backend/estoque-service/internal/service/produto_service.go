package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"korp/estoque-service/internal/domain"
	"korp/estoque-service/internal/repository/sqlc"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

const pgUniqueViolationCode = "23505"

var (
	ErrValidation        = errors.New("validation error")
	ErrProdutoNotFound   = errors.New("produto not found")
	ErrCodigoDuplicado   = errors.New("codigo duplicado")
	ErrSaldoInsuficiente = errors.New("saldo insuficiente")
)

type ProdutoService struct {
	db      *pgxpool.Pool
	queries *sqlc.Queries
}

func NewProdutoService(db *pgxpool.Pool) *ProdutoService {
	return &ProdutoService{
		db:      db,
		queries: sqlc.New(db),
	}
}

func (s *ProdutoService) CreateProduto(ctx context.Context, input domain.UpsertProdutoInput) (domain.Produto, error) {
	if err := validateUpsertInput(input); err != nil {
		return domain.Produto{}, err
	}

	produto, err := s.queries.CreateProduto(ctx, sqlc.CreateProdutoParams{
		Codigo:    strings.TrimSpace(input.Codigo),
		Descricao: strings.TrimSpace(input.Descricao),
		Saldo:     input.Saldo,
	})
	if err != nil {
		if isUniqueViolation(err) {
			return domain.Produto{}, ErrCodigoDuplicado
		}
		return domain.Produto{}, err
	}

	return mapProduto(produto), nil
}

func (s *ProdutoService) ListProdutos(ctx context.Context) ([]domain.Produto, error) {
	produtos, err := s.queries.ListProdutos(ctx)
	if err != nil {
		return nil, err
	}

	result := make([]domain.Produto, 0, len(produtos))
	for _, produto := range produtos {
		result = append(result, mapProduto(produto))
	}

	return result, nil
}

func (s *ProdutoService) GetProdutoByID(ctx context.Context, produtoID string) (domain.Produto, error) {
	parsedID, err := parseUUID(produtoID)
	if err != nil {
		return domain.Produto{}, fmt.Errorf("%w: id invalido", ErrValidation)
	}

	produto, err := s.queries.GetProdutoByID(ctx, parsedID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.Produto{}, ErrProdutoNotFound
		}
		return domain.Produto{}, err
	}

	return mapProduto(produto), nil
}

func (s *ProdutoService) UpdateProduto(ctx context.Context, produtoID string, input domain.UpsertProdutoInput) (domain.Produto, error) {
	if err := validateUpsertInput(input); err != nil {
		return domain.Produto{}, err
	}

	parsedID, err := parseUUID(produtoID)
	if err != nil {
		return domain.Produto{}, fmt.Errorf("%w: id invalido", ErrValidation)
	}

	produto, err := s.queries.UpdateProduto(ctx, sqlc.UpdateProdutoParams{
		ID:        parsedID,
		Codigo:    strings.TrimSpace(input.Codigo),
		Descricao: strings.TrimSpace(input.Descricao),
		Saldo:     input.Saldo,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.Produto{}, ErrProdutoNotFound
		}
		if isUniqueViolation(err) {
			return domain.Produto{}, ErrCodigoDuplicado
		}
		return domain.Produto{}, err
	}

	return mapProduto(produto), nil
}

func (s *ProdutoService) BaixarEstoque(ctx context.Context, input domain.BaixarEstoqueInput) error {
	if len(input.Itens) == 0 {
		return fmt.Errorf("%w: lista de itens vazia", ErrValidation)
	}

	tx, err := s.db.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return err
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()

	qtx := s.queries.WithTx(tx)

	for _, item := range input.Itens {
		if strings.TrimSpace(item.ProdutoID) == "" {
			return fmt.Errorf("%w: produtoId obrigatorio", ErrValidation)
		}
		if item.Quantidade <= 0 {
			return fmt.Errorf("%w: quantidade deve ser maior que zero", ErrValidation)
		}

		parsedID, parseErr := parseUUID(item.ProdutoID)
		if parseErr != nil {
			return fmt.Errorf("%w: produtoId invalido", ErrValidation)
		}

		rowsAffected, decrementErr := qtx.DecrementarSaldoProduto(ctx, sqlc.DecrementarSaldoProdutoParams{
			ID:    parsedID,
			Saldo: item.Quantidade,
		})
		if decrementErr != nil {
			return decrementErr
		}

		if rowsAffected == 0 {
			_, getErr := qtx.GetProdutoByID(ctx, parsedID)
			if errors.Is(getErr, pgx.ErrNoRows) {
				return ErrProdutoNotFound
			}
			if getErr != nil {
				return getErr
			}

			return ErrSaldoInsuficiente
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return err
	}

	return nil
}

func validateUpsertInput(input domain.UpsertProdutoInput) error {
	codigo := strings.TrimSpace(input.Codigo)
	if codigo == "" {
		return fmt.Errorf("%w: codigo obrigatorio", ErrValidation)
	}

	if utf8.RuneCountInString(codigo) > domain.ProdutoCodigoMaxLength {
		return fmt.Errorf("%w: codigo deve ter no maximo %d caracteres", ErrValidation, domain.ProdutoCodigoMaxLength)
	}

	descricao := strings.TrimSpace(input.Descricao)
	if descricao == "" {
		return fmt.Errorf("%w: descricao obrigatoria", ErrValidation)
	}

	if utf8.RuneCountInString(descricao) > domain.ProdutoDescricaoMaxLength {
		return fmt.Errorf("%w: descricao deve ter no maximo %d caracteres", ErrValidation, domain.ProdutoDescricaoMaxLength)
	}

	if input.Saldo < 0 {
		return fmt.Errorf("%w: saldo deve ser maior ou igual a zero", ErrValidation)
	}

	return nil
}

func mapProduto(model sqlc.Produto) domain.Produto {
	return domain.Produto{
		ID:           uuidToString(model.ID),
		Codigo:       model.Codigo,
		Descricao:    model.Descricao,
		Saldo:        model.Saldo,
		CriadoEm:     model.CriadoEm.Time,
		AtualizadoEm: model.AtualizadoEm.Time,
	}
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

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) {
		return false
	}

	return pgErr.Code == pgUniqueViolationCode
}

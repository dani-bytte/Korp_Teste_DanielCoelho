-- name: CreateNotaFiscal :one
INSERT INTO notas_fiscais DEFAULT VALUES
RETURNING id, numero, status, impressa_em, criado_em, atualizado_em;

-- name: GetNotaFiscalByID :one
SELECT id, numero, status, impressa_em, criado_em, atualizado_em
FROM notas_fiscais
WHERE id = $1;

-- name: GetNotaFiscalByIDForUpdate :one
SELECT id, numero, status, impressa_em, criado_em, atualizado_em
FROM notas_fiscais
WHERE id = $1
FOR UPDATE;

-- name: ListNotasFiscais :many
SELECT id, numero, status, impressa_em, criado_em, atualizado_em
FROM notas_fiscais
ORDER BY numero DESC;

-- name: FecharNotaFiscal :execrows
UPDATE notas_fiscais
SET status = 'FECHADA',
    impressa_em = now(),
    atualizado_em = now()
WHERE id = $1
  AND status = 'ABERTA';

-- name: CreateNotaFiscalItem :one
INSERT INTO notas_fiscais_itens (
  nota_fiscal_id,
  produto_id,
  codigo_produto,
  descricao_produto,
  quantidade
)
VALUES ($1, $2, $3, $4, $5)
RETURNING id, nota_fiscal_id, produto_id, codigo_produto, descricao_produto, quantidade, criado_em;

-- name: ListItensByNotaFiscalID :many
SELECT id, nota_fiscal_id, produto_id, codigo_produto, descricao_produto, quantidade, criado_em
FROM notas_fiscais_itens
WHERE nota_fiscal_id = $1
ORDER BY criado_em ASC;

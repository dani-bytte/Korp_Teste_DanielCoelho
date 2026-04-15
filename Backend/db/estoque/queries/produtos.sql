-- name: CreateProduto :one
INSERT INTO produtos (codigo, descricao, saldo)
VALUES ($1, $2, $3)
RETURNING id, codigo, descricao, saldo, criado_em, atualizado_em;

-- name: GetProdutoByID :one
SELECT id, codigo, descricao, saldo, criado_em, atualizado_em
FROM produtos
WHERE id = $1;

-- name: GetProdutoByCodigo :one
SELECT id, codigo, descricao, saldo, criado_em, atualizado_em
FROM produtos
WHERE codigo = $1;

-- name: ListProdutos :many
SELECT id, codigo, descricao, saldo, criado_em, atualizado_em
FROM produtos
ORDER BY criado_em DESC;

-- name: UpdateProduto :one
UPDATE produtos
SET codigo = $2,
    descricao = $3,
    saldo = $4,
    atualizado_em = now()
WHERE id = $1
RETURNING id, codigo, descricao, saldo, criado_em, atualizado_em;

-- name: DecrementarSaldoProduto :execrows
UPDATE produtos
SET saldo = saldo - $2,
    atualizado_em = now()
WHERE id = $1
  AND saldo >= $2;

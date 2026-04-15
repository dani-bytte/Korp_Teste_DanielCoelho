-- +goose Up
CREATE TABLE produtos (
  id UUID PRIMARY KEY DEFAULT uuidv7(),
  codigo VARCHAR(50) NOT NULL UNIQUE,
  descricao VARCHAR(255) NOT NULL,
  saldo INTEGER NOT NULL CHECK (saldo >= 0),
  criado_em TIMESTAMPTZ NOT NULL DEFAULT now(),
  atualizado_em TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- +goose Down
DROP TABLE IF EXISTS produtos;

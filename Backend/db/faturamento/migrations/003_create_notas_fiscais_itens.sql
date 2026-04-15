-- +goose Up
CREATE TABLE notas_fiscais_itens (
  id UUID PRIMARY KEY DEFAULT uuidv7(),
  nota_fiscal_id UUID NOT NULL REFERENCES notas_fiscais(id) ON DELETE CASCADE,
  produto_id UUID NOT NULL,
  codigo_produto VARCHAR(50) NOT NULL,
  descricao_produto VARCHAR(255) NOT NULL,
  quantidade INTEGER NOT NULL CHECK (quantidade > 0),
  criado_em TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_itens_nota_fiscal_id ON notas_fiscais_itens(nota_fiscal_id);

-- +goose Down
DROP INDEX IF EXISTS idx_itens_nota_fiscal_id;
DROP TABLE IF EXISTS notas_fiscais_itens;

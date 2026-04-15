-- +goose Up
CREATE TABLE notas_fiscais (
  id UUID PRIMARY KEY DEFAULT uuidv7(),
  numero BIGINT NOT NULL UNIQUE DEFAULT nextval('nota_fiscal_numero_seq'),
  status VARCHAR(20) NOT NULL DEFAULT 'ABERTA' CHECK (status IN ('ABERTA', 'FECHADA')),
  impressa_em TIMESTAMPTZ NULL,
  criado_em TIMESTAMPTZ NOT NULL DEFAULT now(),
  atualizado_em TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- +goose Down
DROP TABLE IF EXISTS notas_fiscais;

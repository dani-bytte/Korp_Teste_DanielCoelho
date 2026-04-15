CREATE SEQUENCE IF NOT EXISTS nota_fiscal_numero_seq
  START WITH 1
  INCREMENT BY 1
  NO CYCLE;

CREATE TABLE notas_fiscais (
  id UUID PRIMARY KEY DEFAULT uuidv7(),
  numero BIGINT NOT NULL UNIQUE DEFAULT nextval('nota_fiscal_numero_seq'),
  status VARCHAR(20) NOT NULL DEFAULT 'ABERTA' CHECK (status IN ('ABERTA', 'FECHADA')),
  impressa_em TIMESTAMPTZ NULL,
  criado_em TIMESTAMPTZ NOT NULL DEFAULT now(),
  atualizado_em TIMESTAMPTZ NOT NULL DEFAULT now()
);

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

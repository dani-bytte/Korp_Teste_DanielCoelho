-- +goose Up
CREATE SEQUENCE IF NOT EXISTS nota_fiscal_numero_seq
  START WITH 1
  INCREMENT BY 1
  NO CYCLE;

-- +goose Down
DROP SEQUENCE IF EXISTS nota_fiscal_numero_seq;

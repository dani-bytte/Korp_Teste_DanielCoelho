-- +goose Up
CREATE INDEX IF NOT EXISTS idx_produtos_criado_em_desc ON produtos(criado_em DESC);

-- +goose Down
DROP INDEX IF EXISTS idx_produtos_criado_em_desc;

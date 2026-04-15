-- +goose Up
ALTER TABLE notas_fiscais
ADD CONSTRAINT chk_notas_fiscais_fechada_requires_impressa_em
CHECK (status <> 'FECHADA' OR impressa_em IS NOT NULL)
NOT VALID;

ALTER TABLE notas_fiscais
VALIDATE CONSTRAINT chk_notas_fiscais_fechada_requires_impressa_em;

-- +goose Down
ALTER TABLE notas_fiscais
DROP CONSTRAINT IF EXISTS chk_notas_fiscais_fechada_requires_impressa_em;

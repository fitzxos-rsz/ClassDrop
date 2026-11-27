-- +goose Up
ALTER TABLE movimientos ADD COLUMN prestamo_id UUID REFERENCES prestamos(id) ON DELETE RESTRICT;
CREATE INDEX idx_movimientos_prestamo_fecha ON movimientos (prestamo_id, creado_en DESC) WHERE prestamo_id IS NOT NULL;

-- +goose Down
DROP INDEX IF EXISTS idx_movimientos_prestamo_fecha;
ALTER TABLE movimientos DROP COLUMN IF EXISTS prestamo_id;

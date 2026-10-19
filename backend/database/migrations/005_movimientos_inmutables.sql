-- +goose Up
ALTER TABLE movimientos ADD COLUMN usuario_id UUID REFERENCES usuarios(id) ON DELETE RESTRICT;
ALTER TABLE movimientos ADD COLUMN accion TEXT NOT NULL DEFAULT 'edicion';
ALTER TABLE movimientos ADD COLUMN estado_anterior TEXT;
ALTER TABLE movimientos ADD COLUMN estado_nuevo TEXT;
ALTER TABLE movimientos ADD COLUMN ubicacion_anterior_id UUID REFERENCES ubicaciones(id) ON DELETE RESTRICT;
ALTER TABLE movimientos ADD COLUMN ubicacion_nueva_id UUID REFERENCES ubicaciones(id) ON DELETE RESTRICT;
ALTER TABLE movimientos ADD COLUMN nota TEXT;
CREATE INDEX idx_movimientos_accion_fecha ON movimientos (equipo_id, accion, creado_en DESC);
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION reject_movimiento_mutation() RETURNS TRIGGER AS $$ BEGIN RAISE EXCEPTION 'El historial de movimientos es inmutable'; END; $$ LANGUAGE plpgsql;
-- +goose StatementEnd
CREATE TRIGGER trg_movimientos_inmutables BEFORE UPDATE OR DELETE ON movimientos FOR EACH ROW EXECUTE FUNCTION reject_movimiento_mutation();
REVOKE UPDATE, DELETE ON movimientos FROM PUBLIC;
-- +goose Down
DROP TRIGGER IF EXISTS trg_movimientos_inmutables ON movimientos;
DROP FUNCTION IF EXISTS reject_movimiento_mutation();

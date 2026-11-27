-- +goose Up
-- La ubicación actual puede cambiar durante un préstamo; el origen es el
-- resguardo permanente al que vuelve la unidad tras una devolución.
ALTER TABLE equipos ADD COLUMN ubicacion_origen_id UUID REFERENCES ubicaciones(id) ON DELETE RESTRICT;
ALTER TABLE kits ADD COLUMN ubicacion_origen_id UUID REFERENCES ubicaciones(id) ON DELETE RESTRICT;

-- Para datos preexistentes no hay un origen histórico persistido: se toma la
-- ubicación vigente como línea base, sin modificar préstamos ni movimientos.
UPDATE equipos SET ubicacion_origen_id=ubicacion_id WHERE ubicacion_origen_id IS NULL;
UPDATE kits SET ubicacion_origen_id=ubicacion_id WHERE ubicacion_origen_id IS NULL;

ALTER TABLE equipos ALTER COLUMN ubicacion_origen_id SET NOT NULL;
ALTER TABLE kits ALTER COLUMN ubicacion_origen_id SET NOT NULL;

CREATE INDEX idx_equipos_ubicacion_origen ON equipos(ubicacion_origen_id);
CREATE INDEX idx_kits_ubicacion_origen ON kits(ubicacion_origen_id);

-- +goose Down
DROP INDEX IF EXISTS idx_kits_ubicacion_origen;
DROP INDEX IF EXISTS idx_equipos_ubicacion_origen;
ALTER TABLE kits DROP COLUMN IF EXISTS ubicacion_origen_id;
ALTER TABLE equipos DROP COLUMN IF EXISTS ubicacion_origen_id;

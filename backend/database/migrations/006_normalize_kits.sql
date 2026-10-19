-- +goose Up
-- Un equipo pertenece como máximo a un kit. equipos.kit_id es la única relación.
-- La tabla antigua podía expresar pertenencias contradictorias; se migra y desaparece.
UPDATE equipos e SET kit_id = ke.kit_id
FROM kit_equipo ke
WHERE ke.equipo_id = e.id AND e.kit_id IS NULL;

ALTER TABLE kits ADD COLUMN estado equipment_state NOT NULL DEFAULT 'disponible';
ALTER TABLE kits ADD COLUMN ubicacion_id UUID REFERENCES ubicaciones(id) ON DELETE RESTRICT;

-- Para kits existentes, se toma la ubicación del primer componente y se alinea el grupo.
UPDATE kits k SET ubicacion_id = (
  SELECT e.ubicacion_id FROM equipos e WHERE e.kit_id=k.id ORDER BY e.id LIMIT 1
) WHERE k.ubicacion_id IS NULL;
UPDATE equipos e SET estado=k.estado, ubicacion_id=k.ubicacion_id
FROM kits k WHERE e.kit_id=k.id AND k.ubicacion_id IS NOT NULL;

DROP TABLE kit_equipo;
CREATE INDEX idx_equipos_kit ON equipos(kit_id) WHERE kit_id IS NOT NULL;
CREATE INDEX idx_kits_ubicacion ON kits(ubicacion_id);

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION sync_kit_components()
RETURNS TRIGGER AS $$
BEGIN
  UPDATE equipos SET estado=NEW.estado, ubicacion_id=NEW.ubicacion_id WHERE kit_id=NEW.id;
  RETURN NEW;
END; $$ LANGUAGE plpgsql;
-- +goose StatementEnd
CREATE TRIGGER trg_sync_kit_components AFTER UPDATE OF estado, ubicacion_id ON kits
FOR EACH ROW EXECUTE FUNCTION sync_kit_components();

-- Evita que un componente diverja del estado o ubicación de su kit.
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION enforce_kit_component_consistency()
RETURNS TRIGGER AS $$
DECLARE kit_estado equipment_state; kit_ubicacion UUID;
BEGIN
  IF NEW.kit_id IS NULL THEN RETURN NEW; END IF;
  SELECT estado, ubicacion_id INTO kit_estado, kit_ubicacion FROM kits WHERE id=NEW.kit_id;
  IF kit_ubicacion IS NULL THEN
    UPDATE kits SET ubicacion_id=NEW.ubicacion_id, estado=NEW.estado WHERE id=NEW.kit_id;
  ELSIF NEW.estado IS DISTINCT FROM kit_estado OR NEW.ubicacion_id IS DISTINCT FROM kit_ubicacion THEN
    RAISE EXCEPTION 'Los componentes deben compartir estado y ubicación con su kit';
  END IF;
  RETURN NEW;
END; $$ LANGUAGE plpgsql;
-- +goose StatementEnd
CREATE TRIGGER trg_enforce_kit_component BEFORE INSERT OR UPDATE OF kit_id,estado,ubicacion_id ON equipos
FOR EACH ROW EXECUTE FUNCTION enforce_kit_component_consistency();

-- El catálogo muestra los valores efectivos del kit para componentes agrupados.
CREATE OR REPLACE VIEW v_catalogo_equipos AS
SELECT e.id,e.codigo,e.nombre,e.tipo,COALESCE(k.estado,e.estado) AS estado,
       u.nombre AS ubicacion,k.id AS kit_id,k.nombre AS kit_nombre,
       EXISTS (SELECT 1 FROM reservas r WHERE r.recurso_id=e.id AND r.recurso_tipo='equipo' AND r.estado='confirmada' AND now()<upper(r.rango_horario)) AS reservado,
       (SELECT max(upper(r.rango_horario)) FROM reservas r WHERE r.recurso_id=e.id AND r.recurso_tipo='equipo' AND r.estado='confirmada') AS proxima_reserva_fin,
       (now() > (SELECT max(upper(r.rango_horario))+interval '15 minutes' FROM reservas r WHERE r.recurso_id=e.id AND r.recurso_tipo='equipo' AND r.estado='confirmada')) AS vencido
FROM equipos e LEFT JOIN kits k ON k.id=e.kit_id LEFT JOIN ubicaciones u ON u.id=COALESCE(k.ubicacion_id,e.ubicacion_id);
-- +goose Down
DROP TRIGGER IF EXISTS trg_enforce_kit_component ON equipos;
DROP FUNCTION IF EXISTS enforce_kit_component_consistency();
DROP TRIGGER IF EXISTS trg_sync_kit_components ON kits;
DROP FUNCTION IF EXISTS sync_kit_components();
DROP INDEX IF EXISTS idx_kits_ubicacion;
DROP INDEX IF EXISTS idx_equipos_kit;

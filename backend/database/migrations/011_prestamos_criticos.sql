-- +goose Up
-- La fecha límite es un dato del préstamo, también cuando no existe reserva.
ALTER TABLE prestamos ADD COLUMN fin TIMESTAMPTZ;
UPDATE prestamos p
SET fin = COALESCE(
  (SELECT upper(r.rango_horario) AT TIME ZONE 'UTC' FROM reservas r WHERE r.id = p.reserva_id),
  p.salida + interval '1 hour'
)
WHERE fin IS NULL;
ALTER TABLE prestamos ALTER COLUMN fin SET NOT NULL;

-- Conserva el componente escaneado, pero identifica el kit como unidad real prestada.
ALTER TABLE prestamos ADD COLUMN kit_id UUID REFERENCES kits(id) ON DELETE RESTRICT;
UPDATE prestamos p SET kit_id = e.kit_id FROM equipos e WHERE e.id = p.equipo_id;
CREATE UNIQUE INDEX idx_prestamo_activo_kit ON prestamos (kit_id)
WHERE estado = 'activo' AND kit_id IS NOT NULL;
CREATE INDEX idx_prestamos_fin_activo ON prestamos (fin) WHERE estado = 'activo';

-- La lista de pendientes usa siempre la fecha límite persistida.
DROP VIEW IF EXISTS v_pendientes;
CREATE VIEW v_pendientes AS
WITH grace AS (
  SELECT COALESCE(NULLIF(current_setting('app.vencimiento_gracia_min', true), '')::int, 15) AS minutos
)
SELECT p.id AS prestamo_id,
       e.id AS equipo_id,
       e.codigo AS equipo_codigo,
       e.nombre AS equipo_nombre,
       u.id AS profesor_id,
       u.nombre AS profesor_nombre,
       ul.nombre AS ubicacion,
       p.fin,
       e.estado::text AS estado_equipo,
       (now() > p.fin + make_interval(mins => g.minutos)) AS vencido,
       GREATEST(0, floor(extract(epoch FROM (now() - p.fin)) / 60 - g.minutos))::int AS minutos_retraso,
       concat_ws(',', CASE WHEN NOT p.confirmacion_profesor THEN 'profesor' END,
                      CASE WHEN NOT p.confirmacion_admin THEN 'administrativo' END) AS falta_confirmacion
FROM prestamos p
JOIN equipos e ON e.id = p.equipo_id
JOIN usuarios u ON u.id = p.profesor_id
LEFT JOIN ubicaciones ul ON ul.id = e.ubicacion_id
CROSS JOIN grace g
WHERE p.estado = 'activo'
  AND (e.estado = 'pendiente_confirmacion' OR now() > p.fin + make_interval(mins => g.minutos));

-- +goose Down
DROP VIEW IF EXISTS v_pendientes;
DROP INDEX IF EXISTS idx_prestamos_fin_activo;
DROP INDEX IF EXISTS idx_prestamo_activo_kit;
ALTER TABLE prestamos DROP COLUMN IF EXISTS kit_id;
ALTER TABLE prestamos DROP COLUMN IF EXISTS fin;

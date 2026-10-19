-- +goose Up
INSERT INTO permisos(id,nombre,descripcion)
VALUES(gen_random_uuid(),'ver_pendientes','Ver préstamos vencidos y devoluciones pendientes')
ON CONFLICT(nombre) DO NOTHING;

INSERT INTO rol_permiso(rol_id,permiso_id)
SELECT r.id,p.id FROM roles r JOIN permisos p ON p.nombre='ver_pendientes'
WHERE lower(r.nombre)='administrativo' ON CONFLICT DO NOTHING;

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
       COALESCE(upper(r.rango_horario), p.salida AT TIME ZONE 'UTC') AS fin,
       e.estado::text AS estado_equipo,
       CASE WHEN r.id IS NOT NULL
                 AND (now() AT TIME ZONE 'UTC') > upper(r.rango_horario) + make_interval(mins => g.minutos)
            THEN true ELSE false END AS vencido,
       CASE WHEN r.id IS NOT NULL
            THEN GREATEST(0, floor(extract(epoch FROM ((now() AT TIME ZONE 'UTC') - upper(r.rango_horario))) / 60 - g.minutos))::int
            ELSE 0 END AS minutos_retraso,
       concat_ws(',', CASE WHEN NOT p.confirmacion_profesor THEN 'profesor' END,
                      CASE WHEN NOT p.confirmacion_admin THEN 'administrativo' END) AS falta_confirmacion
FROM prestamos p
JOIN equipos e ON e.id=p.equipo_id
JOIN usuarios u ON u.id=p.profesor_id
LEFT JOIN ubicaciones ul ON ul.id=e.ubicacion_id
LEFT JOIN reservas r ON r.id=p.reserva_id
CROSS JOIN grace g
WHERE p.estado='activo'
  AND (e.estado='pendiente_confirmacion'
       OR (r.id IS NOT NULL AND (now() AT TIME ZONE 'UTC') > upper(r.rango_horario) + make_interval(mins => g.minutos)));

-- +goose Down
DROP VIEW IF EXISTS v_pendientes;
DELETE FROM rol_permiso WHERE permiso_id IN (SELECT id FROM permisos WHERE nombre='ver_pendientes');
DELETE FROM permisos WHERE nombre='ver_pendientes';

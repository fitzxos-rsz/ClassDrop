-- +goose Up
CREATE OR REPLACE VIEW v_catalogo_equipos AS
SELECT e.id,
       e.codigo,
       e.nombre,
       e.tipo,
       COALESCE(k.estado,e.estado) AS estado,
       u.nombre AS ubicacion,
       k.id AS kit_id,
       k.nombre AS kit_nombre,
       EXISTS (SELECT 1 FROM reservas r WHERE r.recurso_id=e.id AND r.recurso_tipo='equipo' AND r.estado='confirmada' AND now()<upper(r.rango_horario)) AS reservado,
       (SELECT max(upper(r.rango_horario)) FROM reservas r WHERE r.recurso_id=e.id AND r.recurso_tipo='equipo' AND r.estado='confirmada') AS proxima_reserva_fin,
       (now() > (SELECT max(upper(r.rango_horario))+interval '15 minutes' FROM reservas r WHERE r.recurso_id=e.id AND r.recurso_tipo='equipo' AND r.estado='confirmada')) AS vencido,
       responsable.nombre AS responsable
FROM equipos e
LEFT JOIN kits k ON k.id=e.kit_id
LEFT JOIN ubicaciones u ON u.id=COALESCE(k.ubicacion_id,e.ubicacion_id)
LEFT JOIN LATERAL (
    SELECT profesor.nombre
    FROM prestamos p
    JOIN usuarios profesor ON profesor.id=p.profesor_id
    WHERE p.estado='activo'
      AND (p.equipo_id=e.id OR (e.kit_id IS NOT NULL AND p.kit_id=e.kit_id))
    ORDER BY p.salida DESC
    LIMIT 1
) responsable ON true;

-- +goose Down
DROP VIEW IF EXISTS v_catalogo_equipos;
CREATE VIEW v_catalogo_equipos AS
SELECT e.id,e.codigo,e.nombre,e.tipo,COALESCE(k.estado,e.estado) AS estado,
       u.nombre AS ubicacion,k.id AS kit_id,k.nombre AS kit_nombre,
       EXISTS (SELECT 1 FROM reservas r WHERE r.recurso_id=e.id AND r.recurso_tipo='equipo' AND r.estado='confirmada' AND now()<upper(r.rango_horario)) AS reservado,
       (SELECT max(upper(r.rango_horario)) FROM reservas r WHERE r.recurso_id=e.id AND r.recurso_tipo='equipo' AND r.estado='confirmada') AS proxima_reserva_fin,
       (now() > (SELECT max(upper(r.rango_horario))+interval '15 minutes' FROM reservas r WHERE r.recurso_id=e.id AND r.recurso_tipo='equipo' AND r.estado='confirmada')) AS vencido
FROM equipos e LEFT JOIN kits k ON k.id=e.kit_id LEFT JOIN ubicaciones u ON u.id=COALESCE(k.ubicacion_id,e.ubicacion_id);

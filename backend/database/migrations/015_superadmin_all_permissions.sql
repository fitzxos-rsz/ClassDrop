-- +goose Up
-- El Superadministrador tiene acceso a todas las capacidades existentes.
INSERT INTO rol_permiso(rol_id,permiso_id)
SELECT r.id,p.id
FROM roles r CROSS JOIN permisos p
WHERE lower(r.nombre)='superadministrador'
ON CONFLICT DO NOTHING;

-- +goose Down
DELETE FROM rol_permiso rp
USING roles r, permisos p
WHERE rp.rol_id=r.id
  AND rp.permiso_id=p.id
  AND lower(r.nombre)='superadministrador'
  AND p.nombre <> 'gestionar_cuentas';

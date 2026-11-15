-- +goose Up
-- El SuperAdministrador administra accesos; no opera inventario ni préstamos.
DELETE FROM rol_permiso
WHERE rol_id IN (SELECT id FROM roles WHERE lower(nombre)='superadministrador')
  AND permiso_id IN (SELECT id FROM permisos WHERE nombre='gestionar_usuarios');

-- +goose Down
INSERT INTO rol_permiso(rol_id,permiso_id)
SELECT r.id,p.id FROM roles r CROSS JOIN permisos p
WHERE lower(r.nombre)='superadministrador' AND p.nombre='gestionar_usuarios'
ON CONFLICT DO NOTHING;

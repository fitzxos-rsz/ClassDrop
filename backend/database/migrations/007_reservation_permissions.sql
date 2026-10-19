-- +goose Up
INSERT INTO permisos(id,nombre,descripcion) VALUES(gen_random_uuid(),'gestionar_reservas','Crear y cancelar reservas de cualquier profesor') ON CONFLICT(nombre) DO NOTHING;
INSERT INTO rol_permiso(rol_id,permiso_id)
SELECT r.id,p.id FROM roles r JOIN permisos p ON p.nombre='gestionar_reservas'
WHERE lower(r.nombre)='administrativo' ON CONFLICT DO NOTHING;
-- +goose Down
DELETE FROM rol_permiso WHERE permiso_id IN (SELECT id FROM permisos WHERE nombre='gestionar_reservas');
DELETE FROM permisos WHERE nombre='gestionar_reservas';

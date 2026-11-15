-- +goose Up
ALTER TABLE usuarios ADD COLUMN usuario TEXT;
UPDATE usuarios
SET usuario = lower(regexp_replace(split_part(email, '@', 1), '[^a-zA-Z0-9._-]', '', 'g'))
WHERE usuario IS NULL;
ALTER TABLE usuarios ALTER COLUMN usuario SET NOT NULL;
CREATE UNIQUE INDEX idx_usuarios_usuario_ci ON usuarios (lower(usuario));

INSERT INTO permisos(id,nombre,descripcion)
VALUES(gen_random_uuid(),'gestionar_cuentas','Gestionar cuentas de docentes y secretarías')
ON CONFLICT(nombre) DO NOTHING;

INSERT INTO roles(id,nombre) VALUES(gen_random_uuid(),'SuperAdministrador')
ON CONFLICT DO NOTHING;

INSERT INTO rol_permiso(rol_id,permiso_id)
SELECT r.id,p.id FROM roles r CROSS JOIN permisos p
WHERE lower(r.nombre)='superadministrador'
  AND p.nombre IN ('gestionar_cuentas','gestionar_usuarios')
ON CONFLICT DO NOTHING;

-- +goose Down
DELETE FROM rol_permiso WHERE permiso_id IN (SELECT id FROM permisos WHERE nombre='gestionar_cuentas');
DELETE FROM roles WHERE lower(nombre)='superadministrador';
DELETE FROM permisos WHERE nombre='gestionar_cuentas';
DROP INDEX IF EXISTS idx_usuarios_usuario_ci;
ALTER TABLE usuarios DROP COLUMN usuario;

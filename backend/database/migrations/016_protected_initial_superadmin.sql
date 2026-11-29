-- +goose Up
-- La cuenta creada por el arranque es un punto de recuperación: conserva su
-- acceso y no puede desactivarse ni perder su rol, aunque sí puede cambiar su
-- propia contraseña desde la aplicación.
ALTER TABLE usuarios ADD COLUMN IF NOT EXISTS es_cuenta_inicial BOOLEAN NOT NULL DEFAULT FALSE;

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION prevent_initial_account_deactivation()
RETURNS trigger AS $$
BEGIN
    IF OLD.es_cuenta_inicial AND NOT NEW.activo THEN
        RAISE EXCEPTION 'La cuenta inicial de SuperAdministrador no puede desactivarse';
    END IF;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd

CREATE TRIGGER trg_protect_initial_superadmin
BEFORE UPDATE OF activo ON usuarios
FOR EACH ROW EXECUTE FUNCTION prevent_initial_account_deactivation();

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION prevent_last_active_superadmin()
RETURNS trigger AS $$
DECLARE remaining_superadmins INTEGER;
BEGIN
    IF lower((SELECT nombre FROM roles WHERE id=OLD.rol_id)) <> 'superadministrador' THEN
        RETURN OLD;
    END IF;
    SELECT count(*) INTO remaining_superadmins
    FROM usuarios u JOIN usuario_rol ur ON ur.usuario_id=u.id JOIN roles r ON r.id=ur.rol_id
    WHERE u.activo AND lower(r.nombre)='superadministrador' AND u.id<>OLD.usuario_id;
    IF remaining_superadmins = 0 THEN
        RAISE EXCEPTION 'Debe conservarse al menos un SuperAdministrador activo';
    END IF;
    IF (SELECT es_cuenta_inicial FROM usuarios WHERE id=OLD.usuario_id) THEN
        RAISE EXCEPTION 'La cuenta inicial de SuperAdministrador debe conservar su rol';
    END IF;
    RETURN OLD;
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd

CREATE TRIGGER trg_protect_superadmin_role
BEFORE DELETE ON usuario_rol
FOR EACH ROW EXECUTE FUNCTION prevent_last_active_superadmin();

-- +goose Down
DROP TRIGGER IF EXISTS trg_protect_superadmin_role ON usuario_rol;
DROP FUNCTION IF EXISTS prevent_last_active_superadmin();
DROP TRIGGER IF EXISTS trg_protect_initial_superadmin ON usuarios;
DROP FUNCTION IF EXISTS prevent_initial_account_deactivation();
ALTER TABLE usuarios DROP COLUMN IF EXISTS es_cuenta_inicial;

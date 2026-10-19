-- +goose Up
-- Los roles son datos: su nombre no queda limitado a un enum.
ALTER TABLE roles ALTER COLUMN nombre TYPE TEXT USING nombre::TEXT;
DROP TYPE rol_nombre;
CREATE UNIQUE INDEX idx_roles_nombre_ci ON roles (lower(nombre));

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION prevent_last_active_admin()
RETURNS TRIGGER AS $$
DECLARE remaining_admins INTEGER;
BEGIN
  IF TG_TABLE_NAME = 'usuarios' AND NEW.activo = false AND OLD.activo = true THEN
    SELECT count(*) INTO remaining_admins FROM usuarios u JOIN usuario_rol ur ON ur.usuario_id=u.id JOIN roles r ON r.id=ur.rol_id WHERE u.activo AND lower(r.nombre)='administrativo' AND u.id<>OLD.id;
    IF remaining_admins = 0 THEN RAISE EXCEPTION 'No puede desactivarse el último administrador activo'; END IF;
  ELSIF TG_TABLE_NAME = 'usuario_rol' AND TG_OP='DELETE' THEN
    IF EXISTS (SELECT 1 FROM roles WHERE id=OLD.rol_id AND lower(nombre)='administrativo') AND EXISTS (SELECT 1 FROM usuarios WHERE id=OLD.usuario_id AND activo) THEN
      SELECT count(*) INTO remaining_admins FROM usuarios u JOIN usuario_rol ur ON ur.usuario_id=u.id JOIN roles r ON r.id=ur.rol_id WHERE u.activo AND lower(r.nombre)='administrativo' AND u.id<>OLD.usuario_id;
      IF remaining_admins=0 THEN RAISE EXCEPTION 'No puede quitarse el último administrador activo'; END IF;
    END IF;
  END IF;
  RETURN COALESCE(NEW,OLD);
END; $$ LANGUAGE plpgsql;
-- +goose StatementEnd
CREATE TRIGGER trg_no_last_admin_user BEFORE UPDATE OF activo ON usuarios FOR EACH ROW EXECUTE FUNCTION prevent_last_active_admin();
CREATE TRIGGER trg_no_last_admin_role BEFORE DELETE ON usuario_rol FOR EACH ROW EXECUTE FUNCTION prevent_last_active_admin();
-- +goose Down
DROP TRIGGER IF EXISTS trg_no_last_admin_role ON usuario_rol;
DROP TRIGGER IF EXISTS trg_no_last_admin_user ON usuarios;
DROP FUNCTION IF EXISTS prevent_last_active_admin();
DROP INDEX IF EXISTS idx_roles_nombre_ci;

-- +goose Up

-- Exclusion constraint to prevent overlapping active reservations (ignoring cancelled)
ALTER TABLE reservas ADD CONSTRAINT uq_reserva_no_overlap EXCLUDE USING GIST (
    recurso_id WITH =,
    rango_horario WITH &&
) WHERE (estado <> 'cancelada');

-- Indexes
CREATE UNIQUE INDEX idx_usuarios_email_ci ON usuarios (lower(email));
CREATE UNIQUE INDEX idx_equipos_codigo_active ON equipos (codigo) WHERE estado <> 'baja';
CREATE UNIQUE INDEX idx_prestamo_activo_eq ON prestamos (equipo_id) WHERE estado = 'activo';
CREATE INDEX idx_reservas_profesor ON reservas (profesor_id);
CREATE INDEX idx_reservas_recurso ON reservas (recurso_id);
CREATE INDEX idx_prestamos_profesor ON prestamos (profesor_id);
CREATE INDEX idx_movimientos_equipo ON movimientos (equipo_id);

-- Trigger function for updated_at
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION set_updated_at()
RETURNS TRIGGER AS $$
BEGIN
    NEW.actualizado_en = now();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd

-- Apply trigger to tables with actualizado_en
-- +goose StatementBegin
DO $$
DECLARE r RECORD;
BEGIN
    FOR r IN SELECT tablename FROM pg_tables WHERE schemaname = 'public' AND tablename IN (
        'usuarios','equipos','reservas','prestamos')
    LOOP
        EXECUTE format('CREATE TRIGGER trg_%I_updated BEFORE UPDATE ON %I FOR EACH ROW EXECUTE FUNCTION set_updated_at();', r.tablename, r.tablename);
    END LOOP;
END $$;
-- +goose StatementEnd

-- Trigger to reject reservation on fixed classroom equipment
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION prevent_fixed_equipment_reservation()
RETURNS TRIGGER AS $$
DECLARE is_fixed BOOLEAN;
BEGIN
    IF TG_OP = 'INSERT' THEN
        IF NEW.recurso_tipo = 'equipo' THEN
            SELECT fijo_de_aula INTO is_fixed FROM equipos WHERE id = NEW.recurso_id;
            IF is_fixed THEN
                RAISE EXCEPTION 'No se pueden reservar equipos fijos de aula';
            END IF;
        END IF;
    END IF;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd

CREATE TRIGGER trg_reserva_fixed_check BEFORE INSERT ON reservas FOR EACH ROW EXECUTE FUNCTION prevent_fixed_equipment_reservation();

-- Cambiar roles o desactivar una cuenta revoca las sesiones existentes al incrementar su versión.
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION bump_user_session_version()
RETURNS TRIGGER AS $$
BEGIN
    IF TG_TABLE_NAME = 'usuarios' THEN
        IF OLD.activo IS DISTINCT FROM NEW.activo AND NOT NEW.activo THEN
            NEW.session_version = OLD.session_version + 1;
        END IF;
        RETURN NEW;
    END IF;
    IF TG_OP = 'DELETE' THEN
        UPDATE usuarios SET session_version = session_version + 1 WHERE id = OLD.usuario_id;
        RETURN OLD;
    END IF;
    UPDATE usuarios SET session_version = session_version + 1 WHERE id = NEW.usuario_id;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd

CREATE TRIGGER trg_usuario_session_version BEFORE UPDATE OF activo ON usuarios
FOR EACH ROW EXECUTE FUNCTION bump_user_session_version();
CREATE TRIGGER trg_usuario_rol_session_version AFTER INSERT OR UPDATE OR DELETE ON usuario_rol
FOR EACH ROW EXECUTE FUNCTION bump_user_session_version();

-- Views
CREATE OR REPLACE VIEW v_catalogo_equipos AS
SELECT e.id,
       e.codigo,
       e.nombre,
       e.tipo,
       e.estado,
       u.nombre AS ubicacion,
       k.id AS kit_id,
       k.nombre AS kit_nombre,
       EXISTS (SELECT 1 FROM reservas r WHERE r.recurso_id = e.id AND r.recurso_tipo = 'equipo' AND r.estado = 'confirmada' AND now() < upper(r.rango_horario)) AS reservado,
       (SELECT max(upper(r.rango_horario)) FROM reservas r WHERE r.recurso_id = e.id AND r.recurso_tipo = 'equipo' AND r.estado = 'confirmada') AS proxima_reserva_fin,
       (now() > (SELECT max(upper(r.rango_horario)) + interval '15 minutes' FROM reservas r WHERE r.recurso_id = e.id AND r.recurso_tipo = 'equipo' AND r.estado = 'confirmada')) AS vencido
FROM equipos e
LEFT JOIN ubicaciones u ON e.ubicacion_id = u.id
LEFT JOIN kits k ON e.kit_id = k.id;

CREATE OR REPLACE VIEW v_pendientes AS
SELECT r.id AS reserva_id, r.estado AS reserva_estado, r.fecha, r.rango_horario,
       p.id AS prestamo_id, p.estado AS prestamo_estado, p.salida, p.devolucion
FROM reservas r
LEFT JOIN prestamos p ON p.reserva_id = r.id
WHERE r.estado = 'pendiente' OR p.estado = 'activo';

CREATE OR REPLACE VIEW v_reservas_detalle AS
SELECT r.id,
       r.fecha,
       r.rango_horario,
       r.tipo_clase,
       r.grupo,
       r.recurso_tipo,
       CASE WHEN r.recurso_tipo = 'equipo' THEN e.codigo ELSE k.nombre END AS recurso_codigo,
       u.nombre AS ubicacion,
       usr.nombre AS profesor_nombre,
       r.estado,
       (now() > upper(r.rango_horario) + interval '15 minutes') AS vencido
FROM reservas r
LEFT JOIN equipos e ON r.recurso_tipo = 'equipo' AND r.recurso_id = e.id
LEFT JOIN kits k ON r.recurso_tipo = 'kit' AND r.recurso_id = k.id
LEFT JOIN ubicaciones u ON r.recurso_tipo = 'equipo' AND e.ubicacion_id = u.id
LEFT JOIN usuarios usr ON r.profesor_id = usr.id;

-- +goose Down
DROP VIEW IF EXISTS v_reservas_detalle;
DROP VIEW IF EXISTS v_pendientes;
DROP VIEW IF EXISTS v_catalogo_equipos;
DROP TRIGGER IF EXISTS trg_reserva_fixed_check ON reservas;
DROP FUNCTION IF EXISTS prevent_fixed_equipment_reservation();
DROP TRIGGER IF EXISTS trg_usuarios_updated;
DROP TRIGGER IF EXISTS trg_roles_updated;
DROP TRIGGER IF EXISTS trg_permisos_updated;
DROP TRIGGER IF EXISTS trg_ubicaciones_updated;
DROP TRIGGER IF EXISTS trg_equipos_updated;
DROP TRIGGER IF EXISTS trg_kits_updated;
DROP TRIGGER IF EXISTS trg_reservas_updated;
DROP TRIGGER IF EXISTS trg_prestamos_updated;
DROP TRIGGER IF EXISTS trg_movimientos_updated;
DROP FUNCTION IF EXISTS set_updated_at();
DROP TRIGGER IF EXISTS trg_usuario_rol_session_version ON usuario_rol;
DROP TRIGGER IF EXISTS trg_usuario_session_version ON usuarios;
DROP FUNCTION IF EXISTS bump_user_session_version();
DROP INDEX IF EXISTS idx_prestamo_activo_eq;
DROP INDEX IF EXISTS idx_movimientos_equipo;
DROP INDEX IF EXISTS idx_prestamos_profesor;
DROP INDEX IF EXISTS idx_reservas_profesor;
DROP INDEX IF EXISTS idx_reservas_recurso;
DROP INDEX IF EXISTS idx_equipos_codigo_active;
DROP INDEX IF EXISTS idx_usuarios_email_ci;
DROP CONSTRAINT IF EXISTS uq_reserva_no_overlap ON reservas;
DROP EXTENSION IF EXISTS btree_gist;

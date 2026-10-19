-- +goose Up

INSERT INTO permisos (id, nombre, descripcion) VALUES
    (gen_random_uuid(), 'ver_equipo', 'Ver información de equipos'),
    (gen_random_uuid(), 'crear_reserva', 'Crear reservas'),
    (gen_random_uuid(), 'editar_reserva', 'Editar reservas propias'),
    (gen_random_uuid(), 'eliminar_reserva', 'Eliminar reservas propias'),
    (gen_random_uuid(), 'registrar_prestamo', 'Registrar préstamos'),
    (gen_random_uuid(), 'confirmar_devolucion', 'Confirmar devolución de préstamo'),
    (gen_random_uuid(), 'cierre_forzado', 'Cerrar préstamos vencidos'),
    (gen_random_uuid(), 'gestionar_equipos', 'Crear/editar/borrar equipos'),
    (gen_random_uuid(), 'gestionar_usuarios', 'Crear/editar/borrar usuarios'),
    (gen_random_uuid(), 'ver_historial', 'Ver historial de movimientos');

INSERT INTO roles (id, nombre) VALUES
    (gen_random_uuid(), 'Profesor'),
    (gen_random_uuid(), 'Administrativo');

WITH perms AS (SELECT id, nombre FROM permisos),
     roles AS (SELECT id, nombre FROM roles)
INSERT INTO rol_permiso (rol_id, permiso_id)
SELECT r.id, p.id FROM roles r JOIN permisos p ON (
    (r.nombre = 'Profesor' AND p.nombre IN ('ver_equipo','crear_reserva','editar_reserva','eliminar_reserva'))
    OR (r.nombre = 'Administrativo' AND p.nombre IN ('ver_equipo','registrar_prestamo','confirmar_devolucion','cierre_forzado','gestionar_equipos','gestionar_usuarios','ver_historial'))
);

INSERT INTO ubicaciones (id, nombre, tipo) VALUES
    (gen_random_uuid(), 'Aula 101', 'aula'),
    (gen_random_uuid(), 'Aula 102', 'aula'),
    (gen_random_uuid(), 'Almacén Central', 'almacen'),
    (gen_random_uuid(), 'Dirección de Carrera', 'direccion_carrera');

-- +goose Down
DELETE FROM roles WHERE nombre IN ('Profesor','Administrativo');
DELETE FROM permisos WHERE nombre IN ('ver_equipo','crear_reserva','editar_reserva','eliminar_reserva','registrar_prestamo','confirmar_devolucion','cierre_forzado','gestionar_equipos','gestionar_usuarios','ver_historial');
DELETE FROM ubicaciones WHERE nombre IN ('Aula 101','Aula 102','Almacén Central','Dirección de Carrera');

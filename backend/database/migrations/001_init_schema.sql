-- +goose Up
-- Enable required extensions
CREATE EXTENSION IF NOT EXISTS "btree_gist";
CREATE EXTENSION IF NOT EXISTS "pgcrypto"; -- gen_random_uuid()

-- Enums for states
CREATE TYPE equipment_state AS ENUM ('disponible','en_uso','pendiente_confirmacion','mantenimiento','extraviado','baja');
CREATE TYPE reservation_state AS ENUM ('pendiente','confirmada','cancelada','vencida');
CREATE TYPE loan_state AS ENUM ('activo','devuelto','vencido','cancelado');
CREATE TYPE rol_nombre AS ENUM ('Profesor','Administrativo');

-- Table: usuarios
CREATE TABLE usuarios (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    nombre TEXT NOT NULL,
    email TEXT NOT NULL UNIQUE,
    password_hash TEXT NOT NULL,
    password_temporal BOOLEAN NOT NULL DEFAULT TRUE,
    activo BOOLEAN NOT NULL DEFAULT TRUE,
    session_version BIGINT NOT NULL DEFAULT 1,
    creado_en TIMESTAMPTZ NOT NULL DEFAULT now(),
    actualizado_en TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Table: roles
CREATE TABLE roles (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    nombre rol_nombre NOT NULL UNIQUE,
    creado_en TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Table: permisos
CREATE TABLE permisos (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    nombre TEXT NOT NULL UNIQUE,
    descripcion TEXT,
    creado_en TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Junction tables for users and roles
CREATE TABLE usuario_rol (
    usuario_id UUID NOT NULL REFERENCES usuarios(id) ON DELETE CASCADE,
    rol_id UUID NOT NULL REFERENCES roles(id) ON DELETE CASCADE,
    PRIMARY KEY (usuario_id, rol_id)
);

CREATE TABLE rol_permiso (
    rol_id UUID NOT NULL REFERENCES roles(id) ON DELETE CASCADE,
    permiso_id UUID NOT NULL REFERENCES permisos(id) ON DELETE CASCADE,
    PRIMARY KEY (rol_id, permiso_id)
);

-- Table: ubicaciones
CREATE TABLE ubicaciones (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    nombre TEXT NOT NULL UNIQUE,
    tipo TEXT NOT NULL, -- e.g., 'aula', 'almacen', 'direccion_carrera'
    creado_en TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Table: kits (agrupa varios equipos)
CREATE TABLE kits (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    nombre TEXT NOT NULL UNIQUE,
    creado_en TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Table: equipos (puede pertenecer a un kit)
CREATE TABLE equipos (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    codigo TEXT NOT NULL UNIQUE,
    codigo_qr TEXT NOT NULL UNIQUE,
    nombre TEXT NOT NULL,
    tipo TEXT NOT NULL,
    numero_serie TEXT,
    estado equipment_state NOT NULL DEFAULT 'disponible',
    ubicacion_id UUID NOT NULL REFERENCES ubicaciones(id) ON DELETE RESTRICT,
    kit_id UUID,
    fijo_de_aula BOOLEAN NOT NULL DEFAULT FALSE,
    creado_en TIMESTAMPTZ NOT NULL DEFAULT now(),
    actualizado_en TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT fk_kit FOREIGN KEY (kit_id) REFERENCES kits(id) ON DELETE SET NULL
);

-- Junction table kit_equipo (many‑to‑many)
CREATE TABLE kit_equipo (
    kit_id UUID NOT NULL REFERENCES kits(id) ON DELETE CASCADE,
    equipo_id UUID NOT NULL REFERENCES equipos(id) ON DELETE RESTRICT,
    PRIMARY KEY (kit_id, equipo_id)
);

-- Table: reservas (polymorphic recurso)
CREATE TABLE reservas (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    recurso_id UUID NOT NULL, -- references either equipo or kit
    recurso_tipo TEXT NOT NULL CHECK (recurso_tipo IN ('equipo','kit')),
    profesor_id UUID NOT NULL REFERENCES usuarios(id) ON DELETE RESTRICT,
    fecha DATE NOT NULL,
    rango_horario TSRANGE NOT NULL, -- [inicio, fin)
    tipo_clase TEXT NOT NULL, -- 'clase' or 'extra_clase'
    grupo TEXT NOT NULL,
    receptor_nombre TEXT,
    receptor_grupo TEXT,
    estado reservation_state NOT NULL DEFAULT 'pendiente',
    creado_en TIMESTAMPTZ NOT NULL DEFAULT now(),
    actualizado_en TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Table: prestamos
CREATE TABLE prestamos (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    reserva_id UUID REFERENCES reservas(id) ON DELETE SET NULL,
    equipo_id UUID NOT NULL REFERENCES equipos(id) ON DELETE RESTRICT,
    profesor_id UUID NOT NULL REFERENCES usuarios(id) ON DELETE RESTRICT,
    salida TIMESTAMPTZ NOT NULL,
    devolucion TIMESTAMPTZ,
    confirmacion_profesor BOOLEAN NOT NULL DEFAULT FALSE,
    confirmacion_admin BOOLEAN NOT NULL DEFAULT FALSE,
    motivo_cierre TEXT,
    estado loan_state NOT NULL DEFAULT 'activo',
    creado_en TIMESTAMPTZ NOT NULL DEFAULT now(),
    actualizado_en TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Table: movimientos (histórico inmutable)
CREATE TABLE movimientos (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    equipo_id UUID NOT NULL REFERENCES equipos(id) ON DELETE RESTRICT,
    tipo TEXT NOT NULL, -- tipo de movimiento
    detalle JSONB NOT NULL,
    creado_en TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- +goose Down
DROP TABLE IF EXISTS movimientos;
DROP TABLE IF EXISTS prestamos;
DROP TABLE IF EXISTS reservas;
DROP TABLE IF EXISTS kit_equipo;
DROP TABLE IF EXISTS equipos;
DROP TABLE IF EXISTS kits;
DROP TABLE IF EXISTS ubicaciones;
DROP TABLE IF EXISTS rol_permiso;
DROP TABLE IF EXISTS usuario_rol;
DROP TABLE IF EXISTS permisos;
DROP TABLE IF EXISTS roles;
DROP TABLE IF EXISTS usuarios;
DROP TYPE IF EXISTS rol_nombre;
DROP TYPE IF EXISTS loan_state;
DROP TYPE IF EXISTS reservation_state;
DROP TYPE IF EXISTS equipment_state;
DROP EXTENSION IF EXISTS pgcrypto;
DROP EXTENSION IF EXISTS btree_gist;

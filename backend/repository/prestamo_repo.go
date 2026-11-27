package repository

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"plataformaweb/backend/domain"
	"plataformaweb/backend/transaction"
)

// PrestamoRepository concentra el acceso SQL del ciclo de préstamos. El
// servicio conserva la decisión de negocio y este repositorio solo persiste.
type PrestamoRepository struct{ pool *pgxpool.Pool }

func NewPrestamoRepository(pool *pgxpool.Pool) *PrestamoRepository {
	return &PrestamoRepository{pool: pool}
}

func (r *PrestamoRepository) WithTx(ctx context.Context, fn func(pgx.Tx) error) error {
	return transaction.WithTx(ctx, r.pool, fn)
}

func (r *PrestamoRepository) LockUnidadPorCodigo(ctx context.Context, tx pgx.Tx, codigo string) (domain.UnidadPrestamo, bool, error) {
	var u domain.UnidadPrestamo
	var kit uuid.NullUUID
	var fijo bool
	if err := tx.QueryRow(ctx, `SELECT id,kit_id,fijo_de_aula FROM equipos WHERE codigo=$1`, codigo).Scan(&u.EquipoID, &kit, &fijo); err != nil {
		return u, false, err
	}
	if kit.Valid {
		u.KitID = &kit.UUID
		var state string
		if err := tx.QueryRow(ctx, `SELECT estado::text FROM kits WHERE id=$1 FOR UPDATE`, kit.UUID).Scan(&state); err != nil {
			return u, fijo, err
		}
		rows, err := tx.Query(ctx, `SELECT id FROM equipos WHERE kit_id=$1 ORDER BY id FOR UPDATE`, kit.UUID)
		if err != nil {
			return u, fijo, err
		}
		defer rows.Close()
		for rows.Next() {
			var id uuid.UUID
			if err := rows.Scan(&id); err != nil {
				return u, fijo, err
			}
		}
		if err := rows.Err(); err != nil {
			return u, fijo, err
		}
		u.Estado = domain.EstadoEquipo(state)
		return u, fijo, nil
	}
	var state string
	if err := tx.QueryRow(ctx, `SELECT estado::text FROM equipos WHERE id=$1 FOR UPDATE`, u.EquipoID).Scan(&state); err != nil {
		return u, fijo, err
	}
	u.Estado = domain.EstadoEquipo(state)
	return u, fijo, nil
}

func (r *PrestamoRepository) LockUnidad(ctx context.Context, tx pgx.Tx, equipoID uuid.UUID, kitID *uuid.UUID) (domain.UnidadPrestamo, error) {
	u := domain.UnidadPrestamo{EquipoID: equipoID, KitID: kitID}
	var state string
	var err error
	if kitID != nil {
		err = tx.QueryRow(ctx, `SELECT estado::text FROM kits WHERE id=$1 FOR UPDATE`, *kitID).Scan(&state)
	} else {
		err = tx.QueryRow(ctx, `SELECT estado::text FROM equipos WHERE id=$1 FOR UPDATE`, equipoID).Scan(&state)
	}
	if err != nil {
		return u, err
	}
	u.Estado = domain.EstadoEquipo(state)
	return u, nil
}

func (r *PrestamoRepository) FindActiveByUnitAndProfessor(ctx context.Context, tx pgx.Tx, u domain.UnidadPrestamo, profesorID uuid.UUID) (uuid.UUID, error) {
	var id uuid.UUID
	if u.KitID != nil {
		err := tx.QueryRow(ctx, `SELECT id FROM prestamos WHERE kit_id=$1 AND profesor_id=$2 AND estado='activo'`, *u.KitID, profesorID).Scan(&id)
		return id, err
	}
	err := tx.QueryRow(ctx, `SELECT id FROM prestamos WHERE equipo_id=$1 AND profesor_id=$2 AND estado='activo'`, u.EquipoID, profesorID).Scan(&id)
	return id, err
}

func (r *PrestamoRepository) LockReservasVigentes(ctx context.Context, tx pgx.Tx, u domain.UnidadPrestamo) ([]domain.ReservaActiva, error) {
	var rows pgx.Rows
	var err error
	if u.KitID != nil {
		rows, err = tx.Query(ctx, `SELECT id,profesor_id FROM reservas WHERE estado='confirmada' AND rango_horario @> (now() AT TIME ZONE 'UTC') AND ((recurso_tipo='kit' AND recurso_id=$1) OR (recurso_tipo='equipo' AND recurso_id IN (SELECT id FROM equipos WHERE kit_id=$1))) ORDER BY lower(rango_horario) FOR UPDATE`, *u.KitID)
	} else {
		rows, err = tx.Query(ctx, `SELECT id,profesor_id FROM reservas WHERE estado='confirmada' AND recurso_tipo='equipo' AND recurso_id=$1 AND rango_horario @> (now() AT TIME ZONE 'UTC') ORDER BY lower(rango_horario) FOR UPDATE`, u.EquipoID)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []domain.ReservaActiva{}
	for rows.Next() {
		var x domain.ReservaActiva
		if err := rows.Scan(&x.ID, &x.ProfesorID); err != nil {
			return nil, err
		}
		out = append(out, x)
	}
	return out, rows.Err()
}

func (r *PrestamoRepository) Create(ctx context.Context, tx pgx.Tx, reservaID *uuid.UUID, u domain.UnidadPrestamo, profesorID uuid.UUID, fin time.Time) (uuid.UUID, error) {
	var id uuid.UUID
	err := tx.QueryRow(ctx, `INSERT INTO prestamos(reserva_id,equipo_id,kit_id,profesor_id,salida,fin) VALUES($1,$2,$3,$4,now(),$5) RETURNING id`, reservaID, u.EquipoID, u.KitID, profesorID, fin).Scan(&id)
	return id, err
}

func (r *PrestamoRepository) LockActivo(ctx context.Context, tx pgx.Tx, id uuid.UUID) (domain.PrestamoActivo, error) {
	var p domain.PrestamoActivo
	var kit uuid.NullUUID
	err := tx.QueryRow(ctx, `SELECT id,equipo_id,kit_id,profesor_id,fin,confirmacion_profesor,confirmacion_admin FROM prestamos WHERE id=$1 AND estado='activo' FOR UPDATE`, id).Scan(&p.ID, &p.EquipoID, &kit, &p.ProfesorID, &p.Fin, &p.ConfirmacionProfesor, &p.ConfirmacionAdmin)
	if kit.Valid {
		p.KitID = &kit.UUID
	}
	return p, err
}

func (r *PrestamoRepository) UbicacionExiste(ctx context.Context, tx pgx.Tx, id uuid.UUID) (bool, error) {
	var ok bool
	err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM ubicaciones WHERE id=$1)`, id).Scan(&ok)
	return ok, err
}

func (r *PrestamoRepository) UpdateUnidad(ctx context.Context, tx pgx.Tx, u domain.UnidadPrestamo, state domain.EstadoEquipo, location *uuid.UUID) error {
	if u.KitID != nil {
		_, err := tx.Exec(ctx, `UPDATE kits SET estado=$2::equipment_state,ubicacion_id=COALESCE($3,ubicacion_id) WHERE id=$1`, *u.KitID, state, location)
		return err
	}
	_, err := tx.Exec(ctx, `UPDATE equipos SET estado=$2::equipment_state,ubicacion_id=COALESCE($3,ubicacion_id) WHERE id=$1`, u.EquipoID, state, location)
	return err
}

func (r *PrestamoRepository) ConfirmarProfesor(ctx context.Context, tx pgx.Tx, id uuid.UUID) error {
	_, err := tx.Exec(ctx, `UPDATE prestamos SET confirmacion_profesor=true WHERE id=$1`, id)
	return err
}
func (r *PrestamoRepository) ConfirmarAdmin(ctx context.Context, tx pgx.Tx, id uuid.UUID, state string) error {
	_, err := tx.Exec(ctx, `UPDATE prestamos SET confirmacion_admin=true,estado=$2::loan_state,devolucion=CASE WHEN $2='devuelto' THEN now() ELSE devolucion END WHERE id=$1`, id, state)
	return err
}
func (r *PrestamoRepository) CerrarForzado(ctx context.Context, tx pgx.Tx, id uuid.UUID, motivo string) error {
	_, err := tx.Exec(ctx, `UPDATE prestamos SET estado='devuelto',devolucion=now(),confirmacion_admin=true,motivo_cierre=$2 WHERE id=$1`, id, motivo)
	return err
}

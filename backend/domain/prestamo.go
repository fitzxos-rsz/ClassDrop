package domain

import (
	"time"

	"github.com/google/uuid"
)

// UnidadPrestamo representa el recurso físico bloqueado durante una operación.
// Cuando KitID está presente, EquipoID identifica el componente escaneado y el
// estado pertenece al kit, que es la unidad real de préstamo.
type UnidadPrestamo struct {
	EquipoID uuid.UUID
	KitID    *uuid.UUID
	Estado   EstadoEquipo
}

type PrestamoActivo struct {
	ID                   uuid.UUID
	EquipoID             uuid.UUID
	KitID                *uuid.UUID
	ProfesorID           uuid.UUID
	Fin                  time.Time
	ConfirmacionProfesor bool
	ConfirmacionAdmin    bool
}

type ReservaActiva struct {
	ID         uuid.UUID
	ProfesorID uuid.UUID
}

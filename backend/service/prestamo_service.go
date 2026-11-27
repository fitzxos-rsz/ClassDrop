package service

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"plataformaweb/backend/domain"
	"plataformaweb/backend/repository"
)

type PrestamoService struct {
	repo           *repository.PrestamoRepository
	graciaMin      int
	notificaciones *NotificadorSecretaria
}

type EscanearPrestamoInput struct {
	Codigo     string
	Fin        time.Time
	ProfesorID uuid.UUID
}

func NewPrestamoService(repo *repository.PrestamoRepository, graciaMin int, notificaciones *NotificadorSecretaria) *PrestamoService {
	return &PrestamoService{repo: repo, graciaMin: graciaMin, notificaciones: notificaciones}
}

func (s *PrestamoService) notificarSecretaria(tipo string) {
	if s.notificaciones == nil {
		return
	}
	s.notificaciones.Publicar(tipo)
	slog.Info("staff_notification_published", slog.String("event", tipo))
}

func (s *PrestamoService) Get(ctx context.Context, id, usuarioID uuid.UUID, administrativo bool) (repository.PrestamoDetalle, error) {
	x, err := s.repo.Get(ctx, id)
	if err != nil {
		return x, prestamoError(err, "Préstamo no encontrado")
	}
	if !administrativo && x.ProfesorID != usuarioID {
		return x, domain.NewForbiddenError("No puede consultar este préstamo")
	}
	return x, nil
}
func (s *PrestamoService) ListOwn(ctx context.Context, usuarioID uuid.UUID, limit, offset int) ([]repository.PrestamoDetalle, error) {
	return s.repo.ListOwn(ctx, usuarioID, limit, offset)
}
func (s *PrestamoService) List(ctx context.Context, estado string, profesorID, equipoID *uuid.UUID, limit, offset int) ([]repository.PrestamoDetalle, error) {
	return s.repo.List(ctx, estado, profesorID, equipoID, limit, offset)
}
func (s *PrestamoService) Historial(ctx context.Context, id, usuarioID uuid.UUID, administrativo bool) ([]repository.MovimientoPrestamo, error) {
	if _, err := s.Get(ctx, id, usuarioID, administrativo); err != nil {
		return nil, err
	}
	return s.repo.Movimientos(ctx, id)
}

func (s *PrestamoService) Escanear(ctx context.Context, in EscanearPrestamoInput) (uuid.UUID, error) {
	var id uuid.UUID
	var creado bool
	err := s.repo.WithTx(ctx, func(tx pgx.Tx) error {
		u, fijo, err := s.repo.LockUnidadPorCodigo(ctx, tx, strings.ToUpper(strings.TrimSpace(in.Codigo)))
		if err != nil {
			return prestamoError(err, "Equipo no encontrado")
		}
		if fijo {
			return domain.NewConflictError("Los equipos fijos de aula no se prestan")
		}
		existing, err := s.repo.FindActiveByUnitAndProfessor(ctx, tx, u, in.ProfesorID)
		if err == nil {
			id = existing
			return nil
		}
		if !errors.Is(err, pgx.ErrNoRows) {
			return prestamoError(err, "")
		}
		if u.Estado != domain.EstadoDisponible {
			return domain.NewConflictError("Equipo no disponible")
		}
		reservas, err := s.repo.LockReservasVigentes(ctx, tx, u)
		if err != nil {
			return prestamoError(err, "")
		}
		var reservaID *uuid.UUID
		for _, reserva := range reservas {
			if reserva.ProfesorID != in.ProfesorID {
				return domain.NewConflictError("El equipo está reservado para otro profesor")
			}
			if reservaID == nil {
				x := reserva.ID
				reservaID = &x
			}
		}
		if err := domain.ValidarTransicion(u.Estado, domain.EstadoEnUso); err != nil {
			return domain.NewBadRequestError("Transición de equipo inválida", nil)
		}
		id, err = s.repo.Create(ctx, tx, reservaID, u, in.ProfesorID, in.Fin.UTC())
		if err != nil {
			return prestamoError(err, "")
		}
		creado = true
		if err := s.repo.UpdateUnidad(ctx, tx, u, domain.EstadoEnUso, nil); err != nil {
			return prestamoError(err, "")
		}
		return prestamoError(RegistrarMovimiento(ctx, tx, MovimientoInput{PrestamoID: &id, EquipoID: u.EquipoID, UsuarioID: in.ProfesorID, Accion: domain.MovimientoPrestamoIniciado, EstadoAnterior: string(u.Estado), EstadoNuevo: string(domain.EstadoEnUso)}), "")
	})
	if err == nil && creado {
		s.notificarSecretaria("prestamo_iniciado")
	}
	return id, err
}

func (s *PrestamoService) CambiarUbicacion(ctx context.Context, id, ubicacionID, usuarioID uuid.UUID) error {
	err := s.repo.WithTx(ctx, func(tx pgx.Tx) error {
		p, err := s.repo.LockActivo(ctx, tx, id)
		if err != nil {
			return prestamoError(err, "Préstamo activo no encontrado")
		}
		if p.ProfesorID != usuarioID {
			return domain.NewForbiddenError("No puede modificar este préstamo")
		}
		exists, err := s.repo.UbicacionExiste(ctx, tx, ubicacionID)
		if err != nil {
			return prestamoError(err, "")
		}
		if !exists {
			return domain.NewNotFoundError("Ubicación no encontrada")
		}
		u, err := s.repo.LockUnidad(ctx, tx, p.EquipoID, p.KitID)
		if err != nil {
			return prestamoError(err, "Equipo no encontrado")
		}
		_, ubicacionAnterior, err := s.repo.UbicacionesUnidad(ctx, tx, u)
		if err != nil {
			return prestamoError(err, "")
		}
		if err := s.repo.UpdateUnidad(ctx, tx, u, u.Estado, &ubicacionID); err != nil {
			return prestamoError(err, "")
		}
		return prestamoError(RegistrarMovimiento(ctx, tx, MovimientoInput{PrestamoID: &p.ID, EquipoID: p.EquipoID, UsuarioID: usuarioID, Accion: domain.MovimientoUbicacionActualizada, UbicacionAnteriorID: &ubicacionAnterior, UbicacionNuevaID: &ubicacionID}), "")
	})
	if err == nil {
		s.notificarSecretaria("ubicacion_actualizada")
	}
	return err
}

func (s *PrestamoService) SolicitarDevolucion(ctx context.Context, id, profesorID uuid.UUID) error {
	err := s.repo.WithTx(ctx, func(tx pgx.Tx) error {
		p, err := s.repo.LockActivo(ctx, tx, id)
		if err != nil {
			return prestamoError(err, "Préstamo activo no encontrado")
		}
		if p.ProfesorID != profesorID {
			return domain.NewForbiddenError("No puede devolver este préstamo")
		}
		if p.ConfirmacionProfesor {
			return domain.NewConflictError("La devolución ya fue confirmada por el profesor")
		}
		u, err := s.repo.LockUnidad(ctx, tx, p.EquipoID, p.KitID)
		if err != nil {
			return prestamoError(err, "Equipo no encontrado")
		}
		if err := domain.ValidarTransicion(u.Estado, domain.EstadoPendienteConfirmacion); err != nil {
			return domain.NewBadRequestError("Transición de equipo inválida", nil)
		}
		if err := s.repo.ConfirmarProfesor(ctx, tx, id); err != nil {
			return prestamoError(err, "")
		}
		if err := s.repo.UpdateUnidad(ctx, tx, u, domain.EstadoPendienteConfirmacion, nil); err != nil {
			return prestamoError(err, "")
		}
		return prestamoError(RegistrarMovimiento(ctx, tx, MovimientoInput{PrestamoID: &p.ID, EquipoID: p.EquipoID, UsuarioID: profesorID, Accion: domain.MovimientoDevolucionMarcada, EstadoAnterior: string(u.Estado), EstadoNuevo: string(domain.EstadoPendienteConfirmacion)}), "")
	})
	if err == nil {
		s.notificarSecretaria("devolucion_solicitada")
	}
	return err
}

func (s *PrestamoService) ConfirmarDevolucion(ctx context.Context, id, administrativoID uuid.UUID) error {
	err := s.repo.WithTx(ctx, func(tx pgx.Tx) error {
		p, err := s.repo.LockActivo(ctx, tx, id)
		if err != nil {
			return prestamoError(err, "Préstamo activo no encontrado")
		}
		if p.ConfirmacionAdmin {
			return domain.NewConflictError("La devolución ya fue confirmada por el administrativo")
		}
		u, err := s.repo.LockUnidad(ctx, tx, p.EquipoID, p.KitID)
		if err != nil {
			return prestamoError(err, "Equipo no encontrado")
		}
		origen, actual, err := s.repo.UbicacionesUnidad(ctx, tx, u)
		if err != nil {
			return prestamoError(err, "")
		}
		nextState, loanState := domain.EstadoPendienteConfirmacion, "activo"
		if p.ConfirmacionProfesor {
			nextState, loanState = domain.EstadoDisponible, "devuelto"
		}
		if err := domain.ValidarTransicion(u.Estado, nextState); err != nil {
			return domain.NewBadRequestError("Transición de equipo inválida", nil)
		}
		if err := s.repo.ConfirmarAdmin(ctx, tx, id, loanState); err != nil {
			return prestamoError(err, "")
		}
		var ubicacionDestino *uuid.UUID
		if loanState == "devuelto" {
			ubicacionDestino = &origen
		}
		if err := s.repo.UpdateUnidad(ctx, tx, u, nextState, ubicacionDestino); err != nil {
			return prestamoError(err, "")
		}
		movimiento := MovimientoInput{PrestamoID: &p.ID, EquipoID: p.EquipoID, UsuarioID: administrativoID, Accion: domain.MovimientoDevolucionConfirmada, EstadoAnterior: string(u.Estado), EstadoNuevo: string(nextState)}
		if loanState == "devuelto" {
			movimiento.UbicacionAnteriorID = &actual
			movimiento.UbicacionNuevaID = &origen
		}
		return prestamoError(RegistrarMovimiento(ctx, tx, movimiento), "")
	})
	if err == nil {
		s.notificarSecretaria("devolucion_confirmada")
	}
	return err
}

func (s *PrestamoService) CierreForzado(ctx context.Context, id, administrativoID uuid.UUID, motivo string) error {
	err := s.repo.WithTx(ctx, func(tx pgx.Tx) error {
		p, err := s.repo.LockActivo(ctx, tx, id)
		if err != nil {
			return prestamoError(err, "Préstamo activo no encontrado")
		}
		if !time.Now().After(p.Fin.Add(time.Duration(s.graciaMin) * time.Minute)) {
			return domain.NewConflictError("El préstamo aún no está vencido")
		}
		u, err := s.repo.LockUnidad(ctx, tx, p.EquipoID, p.KitID)
		if err != nil {
			return prestamoError(err, "Equipo no encontrado")
		}
		origen, actual, err := s.repo.UbicacionesUnidad(ctx, tx, u)
		if err != nil {
			return prestamoError(err, "")
		}
		if err := domain.ValidarCierreForzado(u.Estado, domain.EstadoDisponible); err != nil {
			return domain.NewBadRequestError("Transición de equipo inválida", nil)
		}
		if err := s.repo.CerrarForzado(ctx, tx, id, motivo); err != nil {
			return prestamoError(err, "")
		}
		if err := s.repo.UpdateUnidad(ctx, tx, u, domain.EstadoDisponible, &origen); err != nil {
			return prestamoError(err, "")
		}
		return prestamoError(RegistrarMovimiento(ctx, tx, MovimientoInput{PrestamoID: &p.ID, EquipoID: p.EquipoID, UsuarioID: administrativoID, Accion: domain.MovimientoCierreForzado, EstadoAnterior: string(u.Estado), EstadoNuevo: string(domain.EstadoDisponible), UbicacionAnteriorID: &actual, UbicacionNuevaID: &origen, Nota: motivo}), "")
	})
	if err == nil {
		s.notificarSecretaria("cierre_forzado")
	}
	return err
}

// prestamoError evita que fallas previstas de PostgreSQL se filtren como 500.
func prestamoError(err error, notFound string) error {
	if err == nil {
		return nil
	}
	var appErr *domain.AppError
	if errors.As(err, &appErr) {
		return err
	}
	if errors.Is(err, pgx.ErrNoRows) && notFound != "" {
		return domain.NewNotFoundError(notFound)
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case "23505", "23P01":
			return domain.NewConflictError("La operación entra en conflicto con el estado actual")
		case "23503", "23514", "22P02":
			return domain.NewBadRequestError("Datos o transición inválidos", nil)
		}
	}
	return err
}

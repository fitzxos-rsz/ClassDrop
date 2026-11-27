package domain

import "fmt"

type EstadoEquipo string

const (
	EstadoDisponible            EstadoEquipo = "disponible"
	EstadoEnUso                 EstadoEquipo = "en_uso"
	EstadoPendienteConfirmacion EstadoEquipo = "pendiente_confirmacion"
	EstadoMantenimiento         EstadoEquipo = "mantenimiento"
	EstadoExtraviado            EstadoEquipo = "extraviado"
	EstadoBaja                  EstadoEquipo = "baja"
)

func TransicionValida(a, b EstadoEquipo) bool {
	if a == b {
		return true
	}
	return map[EstadoEquipo]map[EstadoEquipo]bool{EstadoDisponible: {EstadoEnUso: true, EstadoMantenimiento: true, EstadoExtraviado: true, EstadoBaja: true}, EstadoEnUso: {EstadoPendienteConfirmacion: true}, EstadoPendienteConfirmacion: {EstadoDisponible: true}, EstadoMantenimiento: {EstadoDisponible: true}, EstadoExtraviado: {EstadoDisponible: true, EstadoBaja: true}}[a][b]
}
func ValidarTransicion(a, b EstadoEquipo) error {
	if !TransicionValida(a, b) {
		return fmt.Errorf("transición inválida: %s a %s", a, b)
	}
	return nil
}

// ValidarCierreForzado modela la única excepción administrativa: un préstamo
// vencido puede liberarse desde en_uso sin pasar por una devolución ordinaria.
func ValidarCierreForzado(a, b EstadoEquipo) error {
	if a == EstadoEnUso && b == EstadoDisponible {
		return nil
	}
	return ValidarTransicion(a, b)
}

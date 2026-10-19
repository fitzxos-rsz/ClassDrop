package handler

import (
	"encoding/json"
	"testing"

	"github.com/google/uuid"
)

func TestReservaInputDecodesSnakeCaseFields(t *testing.T) {
	recursoID := uuid.New()
	body := []byte(`{"recurso_id":"` + recursoID.String() + `","recurso_tipo":"equipo","inicio":"2026-10-18T12:00:00Z","fin":"2026-10-18T13:00:00Z","tipo":"clase","grupo":"A-101","receptor_nombre":"Responsable"}`)

	var input reservaInput
	if err := json.Unmarshal(body, &input); err != nil {
		t.Fatalf("decodificar reserva: %v", err)
	}
	if input.RecursoID != recursoID || input.RecursoTipo != "equipo" || input.ReceptorNombre != "Responsable" {
		t.Fatalf("campos JSON no decodificados correctamente: %+v", input)
	}
}

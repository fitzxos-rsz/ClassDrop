//go:build integration

package database

import (
	"context"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"plataformaweb/backend/config"
)

// TestPostgresAndRedisIntegration is intentionally opt-in: it requires real
// services, supplied through the normal DB_* and REDIS_* environment variables.
func TestPostgresAndRedisIntegration(t *testing.T) {
	if os.Getenv("RUN_INTEGRATION") != "1" {
		t.Skip("set RUN_INTEGRATION=1 with PostgreSQL and Redis available")
	}
	cfg, err := config.LoadConfig()
	if err != nil {
		t.Fatal(err)
	}
	pg, err := NewPostgres(context.Background(), &cfg.DB)
	if err != nil {
		t.Fatal(err)
	}
	defer pg.Close()
	if err := pg.Ping(context.Background()); err != nil {
		t.Fatal(err)
	}
	r, err := NewRedisClient(context.Background(), &cfg.Redis)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	if err := r.Ping(context.Background()); err != nil {
		t.Fatal(err)
	}
}

func TestConcurrentReservationsOnlyOneWins(t *testing.T) {
	if os.Getenv("RUN_INTEGRATION") != "1" {
		t.Skip("set RUN_INTEGRATION=1")
	}
	cfg, err := config.LoadConfig()
	if err != nil {
		t.Fatal(err)
	}
	pg, err := NewPostgres(context.Background(), &cfg.DB)
	if err != nil {
		t.Fatal(err)
	}
	defer pg.Close()
	ctx := context.Background()
	suffix := uuid.NewString()
	var location, equipment uuid.UUID
	professors := []uuid.UUID{uuid.New(), uuid.New()}
	if err = pg.Pool.QueryRow(ctx, `INSERT INTO ubicaciones(nombre,tipo)VALUES($1,'aula') RETURNING id`, `integration-`+suffix).Scan(&location); err != nil {
		t.Fatal(err)
	}
	if err = pg.Pool.QueryRow(ctx, `INSERT INTO equipos(codigo,codigo_qr,nombre,tipo,ubicacion_id)VALUES($1,$1,'Equipo integración','proyector',$2) RETURNING id`, `INT-`+suffix, location).Scan(&equipment); err != nil {
		t.Fatal(err)
	}
	for _, id := range professors {
		if _, err = pg.Pool.Exec(ctx, `INSERT INTO usuarios(id,nombre,email,password_hash)VALUES($1,'Integration',$2,'x')`, id, id.String()+`@test.local`); err != nil {
			t.Fatal(err)
		}
	}
	t.Cleanup(func() {
		_, _ = pg.Pool.Exec(ctx, `DELETE FROM reservas WHERE recurso_id=$1`, equipment)
		_, _ = pg.Pool.Exec(ctx, `DELETE FROM equipos WHERE id=$1`, equipment)
		_, _ = pg.Pool.Exec(ctx, `DELETE FROM ubicaciones WHERE id=$1`, location)
		for _, id := range professors {
			_, _ = pg.Pool.Exec(ctx, `DELETE FROM usuarios WHERE id=$1`, id)
		}
	})
	start := time.Now().Add(2 * time.Hour).UTC().Truncate(time.Second)
	end := start.Add(time.Hour)
	var wg sync.WaitGroup
	results := make(chan error, 2)
	for _, p := range professors {
		wg.Add(1)
		go func(pid uuid.UUID) {
			defer wg.Done()
			_, e := pg.Pool.Exec(ctx, `INSERT INTO reservas(recurso_id,recurso_tipo,profesor_id,fecha,rango_horario,tipo_clase,grupo,estado)VALUES($1,'equipo',$2,$3,tsrange($4,$5,'[)'),'clase','INT','confirmada')`, equipment, pid, start.Format("2006-01-02"), start.Format("2006-01-02 15:04:05"), end.Format("2006-01-02 15:04:05"))
			results <- e
		}(p)
	}
	wg.Wait()
	close(results)
	wins := 0
	for e := range results {
		if e == nil {
			wins++
		}
	}
	if wins != 1 {
		t.Fatalf("expected exactly one reservation, got %d", wins)
	}
}

func TestLoanLifecyclePersistence(t *testing.T) {
	if os.Getenv("RUN_INTEGRATION") != "1" {
		t.Skip("set RUN_INTEGRATION=1")
	}
	cfg, err := config.LoadConfig()
	if err != nil {
		t.Fatal(err)
	}
	pg, err := NewPostgres(context.Background(), &cfg.DB)
	if err != nil {
		t.Fatal(err)
	}
	defer pg.Close()
	ctx := context.Background()
	suffix := uuid.NewString()
	var loc, eq, user, loan uuid.UUID
	user = uuid.New()
	if err = pg.Pool.QueryRow(ctx, `INSERT INTO ubicaciones(nombre,tipo)VALUES($1,'aula') RETURNING id`, `loan-`+suffix).Scan(&loc); err != nil {
		t.Fatal(err)
	}
	if err = pg.Pool.QueryRow(ctx, `INSERT INTO equipos(codigo,codigo_qr,nombre,tipo,ubicacion_id)VALUES($1,$1,'Equipo préstamo','proyector',$2) RETURNING id`, `LOAN-`+suffix, loc).Scan(&eq); err != nil {
		t.Fatal(err)
	}
	if _, err = pg.Pool.Exec(ctx, `INSERT INTO usuarios(id,nombre,email,password_hash)VALUES($1,'Loan',$2,'x')`, user, user.String()+`@test.local`); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_, _ = pg.Pool.Exec(ctx, `DELETE FROM prestamos WHERE equipo_id=$1`, eq)
		_, _ = pg.Pool.Exec(ctx, `DELETE FROM equipos WHERE id=$1`, eq)
		_, _ = pg.Pool.Exec(ctx, `DELETE FROM ubicaciones WHERE id=$1`, loc)
		_, _ = pg.Pool.Exec(ctx, `DELETE FROM usuarios WHERE id=$1`, user)
	})
	if err = pg.Pool.QueryRow(ctx, `INSERT INTO prestamos(equipo_id,profesor_id,salida,fin)VALUES($1,$2,now(),now()+interval '1 hour') RETURNING id`, eq, user).Scan(&loan); err != nil {
		t.Fatal(err)
	}
	if _, err = pg.Pool.Exec(ctx, `UPDATE equipos SET estado='en_uso' WHERE id=$1`, eq); err != nil {
		t.Fatal(err)
	}
	// A second active loan is rejected by the partial unique index.
	if _, err = pg.Pool.Exec(ctx, `INSERT INTO prestamos(equipo_id,profesor_id,salida,fin)VALUES($1,$2,now(),now()+interval '1 hour')`, eq, user); err == nil {
		t.Fatal("expected unique active-loan rejection")
	}
	if _, err = pg.Pool.Exec(ctx, `UPDATE prestamos SET estado='devuelto',confirmacion_profesor=true,confirmacion_admin=true,devolucion=now() WHERE id=$1`, loan); err != nil {
		t.Fatal(err)
	}
	if _, err = pg.Pool.Exec(ctx, `UPDATE equipos SET estado='disponible' WHERE id=$1`, eq); err != nil {
		t.Fatal(err)
	}
	var state string
	var cp, ca bool
	if err = pg.Pool.QueryRow(ctx, `SELECT estado::text,confirmacion_profesor,confirmacion_admin FROM prestamos WHERE id=$1`, loan).Scan(&state, &cp, &ca); err != nil {
		t.Fatal(err)
	}
	if state != "devuelto" || !cp || !ca {
		t.Fatalf("unexpected closure: %s %v %v", state, cp, ca)
	}
}

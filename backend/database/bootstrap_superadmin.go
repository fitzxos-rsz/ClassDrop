package database

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"plataformaweb/backend/service"
)

// BootstrapSuperAdmin crea la cuenta inicial protegida de SuperAdministrador.
// Las credenciales sólo se usan cuando la cuenta aún no existe: un reinicio
// nunca cambia una contraseña elegida desde la aplicación.
func BootstrapSuperAdmin(ctx context.Context, pool *pgxpool.Pool, username, password string) error {
	username = strings.TrimSpace(username)
	if username == "" && password == "" {
		return nil
	}
	if len([]rune(username)) < 3 || len([]rune(username)) > 64 || len([]rune(password)) < 12 || len([]rune(password)) > 128 {
		return fmt.Errorf("credenciales iniciales de SuperAdministrador inválidas")
	}

	tx, err := pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var roleID uuid.UUID
	if err = tx.QueryRow(ctx, `SELECT id FROM roles WHERE lower(nombre)='superadministrador'`).Scan(&roleID); err != nil {
		return fmt.Errorf("rol SuperAdministrador no disponible: %w", err)
	}

	var userID uuid.UUID
	err = tx.QueryRow(ctx, `SELECT id FROM usuarios WHERE lower(usuario)=lower($1)`, username).Scan(&userID)
	if errors.Is(err, pgx.ErrNoRows) {
		// Si hay una cuenta histórica, se conserva intacta: no se renombra ni se
		// reemplaza su contraseña mediante secretos de arranque.
		var existingSuperAdmin bool
		if err = tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM usuario_rol ur JOIN roles r ON r.id=ur.rol_id WHERE lower(r.nombre)='superadministrador')`).Scan(&existingSuperAdmin); err != nil {
			return err
		}
		if !existingSuperAdmin {
			hash, hashErr := service.HashPassword(password)
			if hashErr != nil {
				return hashErr
			}
			err = tx.QueryRow(ctx, `INSERT INTO usuarios(nombre,usuario,email,password_hash,password_temporal,activo,es_cuenta_inicial) VALUES('Superadministrador',$1,$2,$3,false,true,true) RETURNING id`, username, strings.ToLower(username)+"@cuenta.local", hash).Scan(&userID)
		} else {
			return fmt.Errorf("ya existe una cuenta SuperAdministrador; no se crea otra desde el arranque")
		}
	} else if err != nil {
		return err
	}
	if _, err = tx.Exec(ctx, `INSERT INTO usuario_rol(usuario_id,rol_id) VALUES($1,$2) ON CONFLICT DO NOTHING`, userID, roleID); err != nil {
		return err
	}
	if _, err = tx.Exec(ctx, `UPDATE usuarios SET es_cuenta_inicial=true WHERE id=$1`, userID); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

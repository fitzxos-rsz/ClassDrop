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

// BootstrapSuperAdmin crea la primera cuenta de SuperAdministrador o migra la
// cuenta anterior "superadmin". Una vez creada con el usuario configurado, no
// vuelve a cambiar su contraseña en reinicios posteriores.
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
		// Solo migra la cuenta antigua una vez. La cuenta ya actualizada no se
		// sobrescribe para preservar cambios de contraseña posteriores.
		err = tx.QueryRow(ctx, `SELECT id FROM usuarios WHERE lower(usuario)='superadmin'`).Scan(&userID)
		if errors.Is(err, pgx.ErrNoRows) {
			hash, hashErr := service.HashPassword(password)
			if hashErr != nil {
				return hashErr
			}
			err = tx.QueryRow(ctx, `INSERT INTO usuarios(nombre,usuario,email,password_hash,password_temporal,activo) VALUES('Superadministrador',$1,$2,$3,false,true) RETURNING id`, username, strings.ToLower(username)+"@cuenta.local", hash).Scan(&userID)
		} else if err == nil {
			hash, hashErr := service.HashPassword(password)
			if hashErr != nil {
				return hashErr
			}
			_, err = tx.Exec(ctx, `UPDATE usuarios SET nombre='Superadministrador',usuario=$2,password_hash=$3,password_temporal=false,activo=true,session_version=session_version+1 WHERE id=$1`, userID, username, hash)
		}
	}
	if err != nil {
		return err
	}
	if _, err = tx.Exec(ctx, `INSERT INTO usuario_rol(usuario_id,rol_id) VALUES($1,$2) ON CONFLICT DO NOTHING`, userID, roleID); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

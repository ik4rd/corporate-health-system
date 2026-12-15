package migrator

import (
	"context"
	"database/sql"
	"fmt"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"

	"github.com/wellora/wellora/services/api/migrations"
)

const migrationLockKey int64 = 0x77656c6c6f7261

func lockMigrations(databaseURL string) (func(), error) {
	lockDB, err := sql.Open("pgx", databaseURL)
	if err != nil {
		return nil, err
	}
	conn, err := lockDB.Conn(context.Background())
	if err != nil {
		lockDB.Close()
		return nil, err
	}
	if _, err := conn.ExecContext(context.Background(), `SELECT pg_advisory_lock($1)`, migrationLockKey); err != nil {
		conn.Close()
		lockDB.Close()
		return nil, err
	}
	return func() {
		_, _ = conn.ExecContext(context.Background(), `SELECT pg_advisory_unlock($1)`, migrationLockKey)
		_ = conn.Close()
		_ = lockDB.Close()
	}, nil
}

func Up(databaseURL string) error {
	unlock, err := lockMigrations(databaseURL)
	if err != nil {
		return err
	}
	defer unlock()

	db, err := sql.Open("pgx", databaseURL)
	if err != nil {
		return err
	}

	defer db.Close()

	goose.SetBaseFS(migrations.FS)
	if err := goose.SetDialect("postgres"); err != nil {
		return err
	}
	if err := goose.Up(db, "."); err != nil {
		return fmt.Errorf("apply migrations: %w", err)
	}

	return nil
}

func Status(databaseURL string) error {
	db, err := sql.Open("pgx", databaseURL)
	if err != nil {
		return err
	}

	defer db.Close()

	goose.SetBaseFS(migrations.FS)
	if err := goose.SetDialect("postgres"); err != nil {
		return err
	}

	return goose.Status(db, ".")
}

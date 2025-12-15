package db

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"

	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"

	"wallet-api/internal/config"
)

// RunMigrations runs SQL migrations from ./migrations. It's safe to call on every startup.
func RunMigrations(cfg config.Config) error {
	if cfg.DBDriver != "postgres" {
		return nil
	}

	migrationsPath := getenv("MIGRATIONS_PATH", "migrations")
	abs, err := filepath.Abs(migrationsPath)
	if err != nil {
		return fmt.Errorf("abs migrations path: %w", err)
	}

	sqlDB, err := sql.Open("postgres", cfg.DBDSN)
	if err != nil {
		return fmt.Errorf("sql open: %w", err)
	}
	defer sqlDB.Close()

	driver, err := postgres.WithInstance(sqlDB, &postgres.Config{})
	if err != nil {
		return fmt.Errorf("postgres driver: %w", err)
	}

	m, err := migrate.NewWithDatabaseInstance(
		"file://"+abs,
		"postgres",
		driver,
	)
	if err != nil {
		return fmt.Errorf("migrate new: %w", err)
	}

	err = m.Up()
	if err == nil || err == migrate.ErrNoChange {
		return nil
	}
	return err
}

func getenv(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

// Package database provides creating database
package database

import (
	"embed"
	"fmt"
	"log/slog"

	"effective-mobile-test/internal/config"

	"github.com/go-pg/pg/v10"
)

//go:embed migrations.sql
var migrationFS embed.FS

var db *pg.DB

func CreateDatabase(config config.Config) *pg.DB {
	slog.Info(fmt.Sprintf("Connecting to database: %s:%s", config.PgHost, config.PgPort))
	db = pg.Connect(&pg.Options{
		User:     config.PgUser,
		Addr:     fmt.Sprintf("%s:%s", config.PgHost, config.PgPort),
		Password: config.PgPassword,
		Database: config.PgDatabase,
	})

	slog.Info("Database connected, running migrations")
	runMigrations()

	return db
}

func runMigrations() {
	data, err := migrationFS.ReadFile("migrations.sql")
	if err != nil {
		slog.Error("runMigrations: failed to read migration", "error", err)
		return
	}
	_, err = db.Exec(string(data))
	if err != nil {
		slog.Error("runMigrations: failed to execute migration", "error", err)
		return
	}
	slog.Info("runMigrations: executed migrations.sql")
}

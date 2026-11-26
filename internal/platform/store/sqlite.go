// This file owns the schema migrations. Opening the database and running
// them is done by gokit/sqlite.

package store

import (
	"context"
	"database/sql"
	"embed"
	"io/fs"

	"github.com/SoWieMarkus/gokit/sqlite"
)

//go:embed migrations/*.sql
var migrations embed.FS

// Migrations returns the goose migrations of the schema.
func Migrations() fs.FS {
	files, err := fs.Sub(migrations, "migrations")
	if err != nil {
		panic(err) // the directory is embedded, this cannot fail
	}
	return files
}

// Migrate applies all pending migrations.
func Migrate(ctx context.Context, db *sql.DB) error {
	return sqlite.Migrate(ctx, db, Migrations())
}

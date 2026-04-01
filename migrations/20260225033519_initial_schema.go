package migrations

import (
	"context"
	"database/sql"

	"github.com/pressly/goose/v3"
)

func init() {
	goose.AddMigrationContext(upInitialSchema, downInitialSchema)
}

func upInitialSchema(ctx context.Context, tx *sql.Tx) error {
	query := `
	CREATE TABLE arenas (
		id SERIAL PRIMARY KEY,
		name TEXT NOT NULL,
		location TEXT NOT NULL,
		created_at TIMESTAMPTZ DEFAULT NOW(),
		updated_at TIMESTAMPTZ DEFAULT NOW()
	);
	
	CREATE TABLE fields (
		id SERIAL PRIMARY KEY,
		arena_id INTEGER NOT NULL REFERENCES arenas(id) ON DELETE CASCADE,
		name TEXT NOT NULL,
		created_at TIMESTAMPTZ DEFAULT NOW(),
		updated_at TIMESTAMPTZ DEFAULT NOW()
	);

	CREATE TABLE cameras (
		id SERIAL PRIMARY KEY,
		field_id INTEGER NOT NULL REFERENCES fields(id) ON DELETE CASCADE,
		name TEXT NOT NULL,
		ip TEXT NOT NULL,
		port INTEGER NOT NULL,
		channel INTEGER NOT NULL,
		username TEXT NOT NULL,
		password TEXT NOT NULL,
		created_at TIMESTAMPTZ DEFAULT NOW(),
		updated_at TIMESTAMPTZ DEFAULT NOW()
	);
	`

	_, err := tx.ExecContext(ctx, query)
	return err
}

func downInitialSchema(ctx context.Context, tx *sql.Tx) error {
	_, err := tx.ExecContext(
		ctx,
		"DROP TABLE IF EXISTS fields; DROP TABLE IF EXISTS arenas; DROP TABLE IF EXISTS cameras",
	)
	return err
}

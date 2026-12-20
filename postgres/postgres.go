// Package postgres is the PostgreSQL adapter of the store port of OCPP 2.1.
// PostgreSQL 19 or later is the only database the engine supports.
//
// The package holds the SQL of the engine, written by hand: the migrations
// in migrations/ and the queries in queries/. sqlc generates the Go code of
// the queries into package postgres/gen (see sqlc.yaml); pgx is only the
// driver behind database/sql.
//
// The tables live in [Schema], so the engines of OCPP 1.6, 2.0.1 and 2.1
// share one database without clashes (ADR 0027 in evcorehq/ocpp, a
// proposal). The core runs [Migrations] on start; the adapter of the store
// port comes with the first message handler in M5.
package postgres

import (
	"embed"
	"io/fs"
)

// Schema is the PostgreSQL schema that holds every table of the OCPP 2.1
// engine (ADR 0027 in evcorehq/ocpp, a proposal).
const Schema = "ocpp21"

//go:embed migrations/*.sql
var migrations embed.FS

// Migrations returns the SQL migrations of the OCPP 2.1 engine, at the
// root of the returned file system. Each file is named
// <number>_<name>.up.sql, and the files run in the order of their names, in
// [Schema].
func Migrations() (fs.FS, error) {
	// fs.Sub fails only on an invalid path, and "migrations" is a fixed,
	// valid one. Its error is returned as it is.
	return fs.Sub(migrations, "migrations") //nolint:wrapcheck // see above
}

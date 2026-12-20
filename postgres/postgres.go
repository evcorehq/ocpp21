// Package postgres is the PostgreSQL adapter of the store port of OCPP 2.1.
// PostgreSQL 19 or later is the only database the engine supports.
//
// The package holds the SQL of the engine, written by hand: the migrations
// in migrations/ and the queries in queries/. sqlc generates the Go code of
// the queries into package postgres/gen (see sqlc.yaml); pgx is only the
// driver behind database/sql.
//
// The name of every table starts with [Prefix] and an underscore, so the
// engines of OCPP 1.6, 2.0.1 and 2.1 share one database without clashes
// (ADR 0027 in evcorehq/ocpp). The core runs [Migrations] on start; the adapter of the store
// port comes with the first message handler in M5.
package postgres

import (
	"embed"
	"io/fs"
)

// Prefix starts the name of every table, index and type of the OCPP 2.1
// engine, followed by an underscore (ADR 0027 in evcorehq/ocpp).
const Prefix = "ocpp21"

//go:embed migrations/*.sql
var migrations embed.FS

// Migrations returns the SQL migrations of the OCPP 2.1 engine, at the
// root of the returned file system. Each file is named
// <number>_<name>.up.sql, and the files run in the order of their names.
func Migrations() (fs.FS, error) {
	// fs.Sub fails only on an invalid path, and "migrations" is a fixed,
	// valid one. Its error is returned as it is.
	return fs.Sub(migrations, "migrations") //nolint:wrapcheck // see above
}

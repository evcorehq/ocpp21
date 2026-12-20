// Package postgres is the PostgreSQL adapter of the store port of OCPP 2.1.
// PostgreSQL 19 or later is the only database the engine supports.
//
// The package holds the SQL of the engine, written by hand: the migrations
// in migrations/ and the queries in queries/. sqlc generates the Go code of
// the queries into package postgres/gen (see sqlc.yaml); pgx is only the
// driver behind database/sql.
//
// The tables live in the schema ocpp21, so the engines of OCPP 1.6, 2.1
// and 2.1 share one database without clashes (Proposal: one schema per
// version). The core runs the migrations on start; the adapter of the store
// port comes with the first message handler in M5.
package postgres

import "embed"

// Migrations holds the migrations of the schema ocpp21, as plain SQL files
// named <number>_<name>.up.sql. Run them in the order of their names.
//
//go:embed migrations/*.sql
var Migrations embed.FS

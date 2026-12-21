//go:build !unit && !integration

package postgres_test

import (
	"fmt"
	"io/fs"
	"regexp"
	"strings"
	"testing"

	"github.com/evcorehq/ocpp21/postgres"
)

// migrationName is the name every migration follows: a four-digit number,
// then a name in lower case.
// firstMigration is the number of the first migration.
const firstMigration = 1

var migrationName = regexp.MustCompile(
	`^(?P<number>\d{4})_[a-z0-9_]+\.up\.sql$`,
)

// TestMigrations checks that the migrations are numbered from 0001 without a
// gap, and that each one uses the schema of the engine.
func TestMigrations(t *testing.T) {
	t.Parallel()

	migrations, err := postgres.Migrations()
	if err != nil {
		t.Fatalf("Migrations: %v", err)
	}

	names, err := fs.Glob(migrations, "*.sql")
	if err != nil {
		t.Fatalf("Glob: %v", err)
	}

	if names == nil {
		t.Fatal("no migration")
	}

	for index, name := range names {
		number := fmt.Sprintf("%04d", index+firstMigration)
		checkMigration(t, migrations, name, number)
	}
}

func checkMigration(
	t *testing.T, migrations fs.FS, name, number string,
) {
	t.Helper()

	match := migrationName.FindStringSubmatch(name)
	if match == nil {
		t.Fatalf("%s: name does not match <number>_<name>.up.sql", name)
	}

	got := match[migrationName.SubexpIndex("number")]
	if got != number {
		t.Errorf("%s: number %s, want %s", name, got, number)
	}

	content, err := fs.ReadFile(migrations, name)
	if err != nil {
		t.Fatalf("ReadFile(%s): %v", name, err)
	}

	if !strings.Contains(string(content), postgres.Schema+".") {
		t.Errorf("%s: does not use the schema %s", name, postgres.Schema)
	}
}

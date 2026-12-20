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
	`^migrations/(?P<number>\d{4})_[a-z0-9_]+\.up\.sql$`,
)

// TestMigrations checks that the migrations are numbered from 0001 without a
// gap, and that each one uses the schema ocpp21.
func TestMigrations(t *testing.T) {
	t.Parallel()

	names, err := fs.Glob(postgres.Migrations, "migrations/*.sql")
	if err != nil {
		t.Fatalf("Glob: %v", err)
	}

	if names == nil {
		t.Fatal("no migration")
	}

	for index, name := range names {
		checkMigration(t, name, fmt.Sprintf("%04d", index+firstMigration))
	}
}

func checkMigration(t *testing.T, name, number string) {
	t.Helper()

	match := migrationName.FindStringSubmatch(name)
	if match == nil {
		t.Fatalf("%s: name does not match <number>_<name>.up.sql", name)
	}

	got := match[migrationName.SubexpIndex("number")]
	if got != number {
		t.Errorf("%s: number %s, want %s", name, got, number)
	}

	content, err := fs.ReadFile(postgres.Migrations, name)
	if err != nil {
		t.Fatalf("ReadFile(%s): %v", name, err)
	}

	if !strings.Contains(string(content), "ocpp21.") {
		t.Errorf("%s: does not use the schema ocpp21", name)
	}
}

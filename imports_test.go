package ocpp21_test

import (
	"go/parser"
	"go/token"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

const (
	module    = "github.com/evcorehq/ocpp21"
	separator = "/"
)

// domainPackages returns the packages that hold the model. They know no SQL,
// gRPC, queue or WebSocket.
func domainPackages() []string {
	return []string{"chargingstation", "transaction", "devicemodel", "events"}
}

// TestDomainImports checks that each domain package imports only the
// standard library, the OCPP 2.1 primitive libraries and other domain
// packages.
func TestDomainImports(t *testing.T) {
	t.Parallel()

	for _, dir := range domainPackages() {
		files, err := filepath.Glob(filepath.Join(dir, "*.go"))
		if err != nil {
			t.Fatalf("Glob(%s): %v", dir, err)
		}

		for _, file := range files {
			checkImports(t, file)
		}
	}
}

func checkImports(t *testing.T, file string) {
	t.Helper()

	if strings.HasSuffix(file, "_test.go") {
		return
	}

	parsed, err := parser.ParseFile(
		token.NewFileSet(), file, nil, parser.ImportsOnly,
	)
	if err != nil {
		t.Fatalf("ParseFile(%s): %v", file, err)
	}

	for _, spec := range parsed.Imports {
		path, err := strconv.Unquote(spec.Path.Value)
		if err != nil {
			t.Fatalf("%s: import %s: %v", file, spec.Path.Value, err)
		}

		if !allowed(path) {
			t.Errorf("%s imports %s: a domain package may not", file, path)
		}
	}
}

// allowed reports whether a domain package may import path: the standard
// library, the OCPP 2.1 primitive libraries and the domain packages.
func allowed(path string) bool {
	first, _, _ := strings.Cut(path, separator)
	if !strings.Contains(first, ".") {
		return true
	}

	allowedPaths := []string{
		module + "types",
		module + "messages",
		module + "j",
	}
	for _, dir := range domainPackages() {
		allowedPaths = append(allowedPaths, module+separator+dir)
	}

	for _, each := range allowedPaths {
		if path == each || strings.HasPrefix(path, each+separator) {
			return true
		}
	}

	return false
}

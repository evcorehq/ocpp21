# Changelog

All notable changes to this project are listed in this file.

The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
with the section names of Conventional Changelog. The project follows
[Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Features

- Add the package skeleton: the Charging Station and Transaction
  aggregates, the device model, the store, Decider and events ports (a save
  takes the domain events for the outbox), the in-memory store, the
  PostgreSQL adapter (`Schema`, `Migrations`, first migration, sqlc
  queries) and empty gRPC packages.

### Build System

- Add bats tests of the release scripts (`scripts/*.bats`, from the shared
  template), the `make test-scripts` target and the CI job "Script tests",
  which the required checks now include.
- Add the shared tooling of the evcore Go repositories: CI (lint, tests with
  the race detector, API diff), Makefile, release script, docs layout,
  AGENTS.md and the license files.
- Restore the Dependency Review workflow: it checks the dependencies a pull
  request adds or changes, now that the dependency graph is on.
- Rename the PostgreSQL test setting `DATABASE_URL` to
  `OCPP_DATABASE_URL` in the Makefile and CI, the name the other evcore
  repositories use.
- Adopt the testing policy in [docs/testing.md](docs/testing.md): each test
  file has one level (unit, functional or integration) set by its name and
  build constraint. CI runs every level under `-race`, holds each package
  to 70% coverage and checks the level of each test file. New `make`
  targets: `check`, `test-unit`, `test-functional`, `test-integration`,
  `test-coverage-html`, `lint-levels`. The `postgres`, `race`, `fuzz` and
  `bench` build tags, `make test-postgres`, `make test-all` and the
  "PostgreSQL 19 tests" CI job are gone: integration tests will start
  PostgreSQL 19 with Testcontainers, through `testdb` of
  `github.com/evcorehq/testkit`.
  ([#7](https://github.com/evcorehq/ocpp21/pull/7))

### Documentation

- Add the README, AGENTS.md and package documentation: the CSMS side of
  OCPP 2.1, what it does and never does, and the OCPP 2.1 terminology.

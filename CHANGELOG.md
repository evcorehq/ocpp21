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

- Add the shared tooling of the evcore Go repositories: CI (lint, tests with
  the race detector, API diff), Makefile, release script, docs layout,
  AGENTS.md and the license files.
- Restore the Dependency Review workflow: it checks the dependencies a pull
  request adds or changes, now that the dependency graph is on.
- Rename the PostgreSQL test setting `DATABASE_URL` to
  `OCPP_DATABASE_URL` in the Makefile and CI, the name the other evcore
  repositories use.

### Documentation

- Add the README, AGENTS.md and package documentation: the CSMS side of
  OCPP 2.1, what it does and never does, and the OCPP 2.1 terminology.

# AGENTS.md

This file is for people and coding agents who change `ocpp21`. It lists
the tools you need, the commands to run and the rules of the project.
[CONTRIBUTING.md](CONTRIBUTING.md) explains the pull request process.

## What this repository is

`ocpp21` is the CSMS side of OCPP 2.1 as an embeddable Go library.

It is the OCPP 2.1 engine of the evcore OCPP engine, and any other
project can use it on its own. It holds:

- The domain of OCPP 2.1 on the CSMS side: what the CSMS does for each
  message of Part 2, and the protocol state that a Charging Station reports.
- The device model (Components and Variables) as a package of this module,
  because it shares the module's release rhythm.
- Its ports: the store, the Decider (business answers from the CSMS) and
  the events.
- An in-memory store.

It holds nothing else:

- The datatypes and enumerations and their rules belong to
  [`ocpp21types`](https://github.com/evcorehq/ocpp21types).
- The messages and the rules of their fields belong to
  [`ocpp21messages`](https://github.com/evcorehq/ocpp21messages).
- The JSON encoding (OCPP-J 2.1, Part 4) belongs to
  [`ocpp21j`](https://github.com/evcorehq/ocpp21j).
- The rules of OCPP-J for a CALL (the pending CALL of each direction, its
  timeout, the order of messages, SEND and CALLRESULTERROR) belong to
  [`ocppcore`](https://github.com/evcorehq/ocppcore).
- WebSocket connections belong to
  [`ocppws`](https://github.com/evcorehq/ocppws) and the gateway.
- OCPP 1.6 and OCPP 2.0.1 belong to
  [`ocpp16`](https://github.com/evcorehq/ocpp16) and
  [`ocpp201`](https://github.com/evcorehq/ocpp201).
  Share no model with them.
- Business answers, IdTokens, users, tariffs and billing belong to the CSMS.
  Never store IdTokens.

Do not check a rule of a datatype, a message or OCPP-J again here. Call the
library that owns it.

## Terminology

The code uses the words of OCPP 2.1. Reading the code should feel like
reading the spec.

| Spec term | Meaning |
| --- | --- |
| Charging Station | The station. "Charge Point" is the 1.6 word: do not use it here |
| CSMS | Charging Station Management System, the side this module implements |
| EVSE | An independently operated and managed part of a Charging Station; `evseId` 0 means the Charging Station as a whole |
| Connector | An outlet of an EVSE; `connectorId` counts from 1 within its EVSE |
| IdToken | The identifier of a user or a card, with its type |
| Transaction | A charging session, reported by TransactionEvent with a `transactionId` and a `seqNo` |
| Device model | The Components and Variables that describe a Charging Station |
| Functional block | A group of use cases of Part 2, such as A Security, B Provisioning, E Transactions |

## Prerequisites

- Go 1.26 or later (the minimum in `go.mod`).
- `make` and `git`.
- For `make lint`: [golangci-lint](https://golangci-lint.run/) v2.15.0, the
  version CI pins. It runs staticcheck, so staticcheck needs no install of
  its own.
- For `make lint-md`: [Node.js](https://nodejs.org/), for `npx`. The target
  runs markdownlint-cli at the version that CI pins.
- For `make format`: [gci](https://github.com/daixiang0/gci),
  [gofumpt](https://github.com/mvdan/gofumpt),
  [golines](https://github.com/segmentio/golines) and
  [ripgrep](https://github.com/BurntSushi/ripgrep) (`rg`).
- For `make test-integration`, `make test-coverage` and `make check`:
  Docker. The integration tests start PostgreSQL 19 in a container with
  Testcontainers ([docs/testing.md](docs/testing.md) section 5). Without
  Docker, a plain `go test ./...` skips them. This repository has no
  integration test yet.

`make api-diff` and `make release-check` download their tools with `go run`.

## Commands

The `Makefile` is the same in every Go repository of the engine.

| Command | What it does |
| --- | --- |
| `make build` | Compile every package, and every command under `./cmd` into `bin/` |
| `make test` | Coverage run of every level, then the fuzzers |
| `make check` | Lint, unit, functional and integration tests, and build: what CI checks |
| `make test-unit` | Unit tests only (`*_test.go`, `-tags=unit`) |
| `make test-functional` | Functional tests only (`*_functional_test.go`, `-tags=functional`) |
| `make test-integration` | Integration tests only (`*_integration_test.go`, `-tags=integration`), on PostgreSQL 19 in Docker |
| `make test-race` | Every level with the race detector |
| `make test-coverage` | Every level under `-race`, each package held to its floor (70%, `cmd/*` 50%) |
| `make test-coverage-html` | The coverage report, in `reports/coverage.html` |
| `make test-example` | The `Example` functions |
| `make test-fuzz` | Each fuzz target for `FUZZ_TIME` (default 5s), if any |
| `make test-bench` | Benchmarks, saved to `reports/bench.txt`, if any |
| `make test-scripts` | The bats tests of the shell scripts (`scripts/*.bats`). Needs bats 1.13.0 |
| `make lint` | golangci-lint, go vet (also with `GOARCH=386`) and the test-levels check. It fails on any finding |
| `make lint-levels` | The test-levels check alone (docs/testing.md section 4) |
| `make lint-md` | markdownlint on every Markdown file. It fails on any finding |
| `make readmes` | Write the README of each package inside the module from its Go comments and examples |
| `make lint-readmes` | Check that those READMEs are up to date |
| `make format` | Format the code |
| `make api-diff` | Exported API changes compared with `origin/main` |
| `make release-check` | Exported API changes since the latest release, and the suggested next version |

## Rules

- **Stable rules are locked.** The check "Engine / Strictness" runs the rules of
  the OCPP spec in `strict/` of `ocpp-conformance` against the engine with this
  change. When a rule fails, correct the code. Never edit, skip or delete a
  stable rule, never change `strict/stable.lock`, and never run
  `scripts/strict.sh sign` or `remove`. If the rule looks wrong, stop and show
  the maintainer the text of the spec
  ([strict.md](https://github.com/evcorehq/ocpp-conformance/blob/main/docs/strict.md)).
- **Spec first.** Every OCPP rule cites its section, table, requirement id
  or errata item. When the code and the spec differ, the spec wins. The spec
  source is the repository `aasanchez/ocpp.md` (`OCPP16.md`, `OCPP201.md`,
  `OCPP21.md`).
- **Tie-breaker.** When the spec is not conclusive, follow EVerest
  (libocpp) and cite it.
- **Standard library first.** An outside module comes in only when the plan
  lists it. Add it to `depguard` in `golangci.yml` and to the "Dependencies"
  table of the README, with its reason. Logging is `log/slog`. Tests use
  `testing` only, plus `testdb` for integration tests: no testify.
- **One way imports.** Pieces import from the low pieces up to the two
  programs. No piece imports `ocpp-gateway` or `evcorehq/ocpp`.
- **Domain code is pure.** Domain packages import only the OCPP primitive
  libraries. They know no SQL, no gRPC, no queue and no websocket. Stores,
  queues and APIs are ports, with adapters in their own sub-packages.
- **Report, do not decide.** A library returns errors. It never panics, logs
  or exits. Only a `main` package under `./cmd` logs and exits.
- **Minimal API.** Export only what a caller needs. Weigh every new exported
  name.
- **Tests follow [docs/testing.md](docs/testing.md).** Each test file has
  one level (unit, functional, integration), set by its name and build
  constraint; a change adds the tests its section 3 asks for.
- **Definition of done.** A change updates the tests, examples, godoc,
  `doc.go`, README and a line under `Unreleased` in `CHANGELOG.md`, in the
  same pull request.
- **Package READMEs.** `make readmes` writes the README of every package
  below the module root. Change the package comment or the example, not the
  README.
- **Open points.** When the plan leaves a point open that changes an API,
  stored data or a certification result, write your reading as "Proposal"
  in the ADR or pull request. Do not settle it alone.
- **Generated code.** Files from sqlc or buf are generated: change the
  `.sql` or `.proto` source and generate them again. Do not edit them by
  hand. golangci-lint skips them.
- **Branches** follow [Conventional Branch](https://conventionalbranch.org/):
  `feature/`, `bugfix/`, `hotfix/`, `release/` or `chore/`, then a short
  description in lower case with hyphens.
- **Commits** follow [Conventional Commits](https://www.conventionalcommits.org/).
  Mark a breaking change with `type!:` or a `BREAKING CHANGE:` footer.
- **No AI attribution** in commits, pull requests, issues, reviews or code
  comments.
- **Plain language** (ISO 24495-1) in docs, godoc and error text: lead with
  the point, short sentences, active voice.

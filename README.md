# ocpp21

[![CI](https://github.com/evcorehq/ocpp21/actions/workflows/ci.yml/badge.svg)](https://github.com/evcorehq/ocpp21/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/evcorehq/ocpp21.svg)](https://pkg.go.dev/github.com/evcorehq/ocpp21)
[![Go version](https://img.shields.io/github/go-mod/go-version/evcorehq/ocpp21?logo=go)](#requirements)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

`ocpp21` is the CSMS side of OCPP 2.1 as an embeddable Go library.

> **Status:** in development, before v1.0.0. The API can change in any
> commit. Other repositories pin this module by commit until v1.0.0.
> [CHANGELOG.md](CHANGELOG.md) lists each change.

## Overview

OCPP 2.1 calls the two actors the Charging Station and the Charging
Station Management System (CSMS). `ocpp21` does at the protocol level what
the spec says a CSMS does, and nothing more. It follows OCPP 2.1 Edition 2.

It answers the messages that a Charging Station initiates, such as
BootNotification, Authorize and TransactionEvent. It sends the messages that
a CSMS initiates, such as RequestStartTransaction and SetVariables. It keeps
the protocol state that each Charging Station reports: its EVSEs and
connectors, its transactions and its device model. An in-memory store comes
with the module. The tables of the engine, and its gRPC APIs, are in
[`ocpp`](https://github.com/evcorehq/ocpp).

| It does | It never does |
| --- | --- |
| The CSMS side of each OCPP 2.1 message, with its spec requirement ids | Decide a business answer, such as whether an IdToken may charge: the CSMS answers through the Decider port |
| Keep the protocol state each Charging Station reports, behind a store port | Store IdTokens, users, tariffs or billing data: they belong to the CSMS |
| Keep the device model (Components and Variables) as a package | Open a WebSocket or hold a connection: [`ocppj-ws`](https://github.com/evcorehq/ocppj-ws) and the gateway do |
| Emit domain events through the events port | Track a pending CALL or apply a timeout: [`ocppcore`](https://github.com/evcorehq/ocppcore) does |
| Use the spec's words for every name | Check a rule of a datatype, a message or OCPP-J: [`ocpp21types`](https://github.com/evcorehq/ocpp21types), [`ocpp21messages`](https://github.com/evcorehq/ocpp21messages) and [`ocpp21j`](https://github.com/evcorehq/ocpp21j) do |
| Stay its own bounded context | Know OCPP 1.6 or OCPP 2.0.1: [`ocpp16`](https://github.com/evcorehq/ocpp16), [`ocpp201`](https://github.com/evcorehq/ocpp201) do |

`ocpp21` is one piece of the evcore OCPP engine. Every piece can be used
alone, by any project.

## Requirements

- Go 1.26 or later.

## Install

```sh
go get github.com/evcorehq/ocpp21
```

## Usage

A `dispatch.Dispatcher` answers each message of the Charging Station, saves what
it reports, and asks the Decider for each business answer:

```go
dispatcher := dispatch.New(dispatch.Config{
    Store:   memstore.New(),
    Decider: csms, // your implementation of decider.Decider
    Now:     time.Now,
})
```

The caller runs the connection: it reads the CALLs, writes the answers and keeps
one CALL in flight. The package `session` of
[`ocpp`](https://github.com/evcorehq/ocpp) does that.

Each package has a runnable example on pkg.go.dev.

## Packages

| Package | What it holds |
| --- | --- |
| [`dispatch`](dispatch) | The answer to each message of a Charging Station, and what it may send before it is accepted (B01 to B03) |
| [`credentials`](credentials) | The changes of the password and of the security profile over OCPP (A01, A05) |
| [`chargingstation`](chargingstation) | The Charging Station aggregate: the last boot, the registration status, the connectors and the meter values |
| [`transaction`](transaction) | The Transaction aggregate: its events, in the order of their seqNo (functional block E) |
| [`devicemodel`](devicemodel) | The device model: the Variables that NotifyReport reports (B07, B08) |
| [`store`](store) | The store port |
| [`decider`](decider) | The Decider port: the business answers of the CSMS |
| [`events`](events) | The domain events ([ADR 0001](docs/adr/0001-one-event-per-message.md)) |
| [`memstore`](memstore) | The in-memory adapter of the store port, for tests and embedders |

The domain packages (`chargingstation`, `transaction`, `devicemodel`,
`events`) import only the standard library and the OCPP 2.1 primitive
libraries.

## Dependencies

The standard library comes first. This module uses only these outside
modules:

| Module | Why |
| --- | --- |
| [`ocpp21types`](https://github.com/evcorehq/ocpp21types) | The OCPP 2.1 datatypes and enumerations |
| [`ocpp21messages`](https://github.com/evcorehq/ocpp21messages) | The OCPP 2.1 messages |
| [`ocpp21j`](https://github.com/evcorehq/ocpp21j) | OCPP-J 2.1: the frames, the JSON of each message and its checks |
| [`ocppsecurity`](https://github.com/evcorehq/ocppsecurity) | The security profiles and the hash of a password |

## Tests

[docs/testing.md](docs/testing.md) is the testing policy: the test levels,
what a change owes, and how to run each level. Unit tests are `*_test.go`,
functional tests `*_functional_test.go`, integration tests
`*_integration_test.go`; each file's build constraint matches its name.
This repository has no integration test yet, so no test needs Docker.

```sh
make check          # Lint, unit, functional and integration tests, build
make test-coverage  # Every level under -race, each package held to its floor
```

[AGENTS.md](AGENTS.md) lists every `make` target.

## Spec

The OCPP 2.1 spec is in
[aasanchez/ocpp.md](https://github.com/aasanchez/ocpp.md): `OCPP21.md`, with
OCPP-J 2.1 as Part 4.

## Documentation

- [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp21): the API
  reference and the runnable examples.
- [docs/](docs/README.md): design notes, the testing policy and
  architecture decision records.
- [AGENTS.md](AGENTS.md): the commands and rules for people and coding
  agents who change this repository.

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md). By opening a pull request you accept
the [Contributor License Agreement](CLA.md).

## License

[MIT](LICENSE), copyright Alexis Sánchez.

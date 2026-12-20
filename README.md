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
with the module. The PostgreSQL adapter and the gRPC servers are
sub-packages, so an embedder that does not use them does not import them.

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

The module is a skeleton: the aggregates, the ports and the in-memory
store exist; the message handlers come in M5. A Charging Station boots, and
the store keeps it:

```go
identity, err := ocpp21j.NewChargingStationIdentity("CS001")
if err != nil {
    return err
}

station, err := chargingstation.New(identity).Boot(
    bootRequest.ChargingStation(), // from a BootNotificationRequest
    ocpp21types.RegistrationStatusEnumTypeAccepted, // from the Decider
)
if err != nil {
    return err
}

memory := memstore.New()
err = memory.SaveChargingStation(ctx, station)
```

Each package has a runnable example on pkg.go.dev.

## Packages

Every design point below is a Proposal until the M0 ADRs confirm it.

| Package | What it holds |
| --- | --- |
| `chargingstation` | The Charging Station aggregate: identity, ChargingStationType and registration status (B01 to B03) |
| `transaction` | The Transaction aggregate: transactionId, highest seqNo, Ended (functional block E) |
| `devicemodel` | The device model: Components, Variables and their attributes, as NotifyReport reports them (B07, B08) |
| `store` | The store port: one repository per aggregate |
| `decider` | The Decider port: business answers from the CSMS, and the spec fallback per message |
| `events` | The events port: domain events for the Events API |
| `memstore` | The in-memory adapter of the store port, for tests and embedders |
| `postgres` | The PostgreSQL 19 adapter: migrations and queries in SQL, Go code from sqlc in `postgres/gen`, tables in the schema `ocpp21` |
| `grpc/command`, `grpc/events`, `grpc/data`, `grpc/decider` | Empty in M0: the gRPC servers and the Decider client of the OCPP 2.1 APIs |

The domain packages (`chargingstation`, `transaction`, `devicemodel`,
`events`) import only the standard library and the OCPP 2.1 primitive
libraries.

## Dependencies

The standard library comes first. This module uses only these outside
modules:

| Module | Why |
| --- | --- |
| [`ocpp21types`](https://github.com/evcorehq/ocpp21types) | The OCPP 2.1 datatypes and enumerations |
| [`ocpp21messages`](https://github.com/evcorehq/ocpp21messages) | The OCPP 2.1 messages, used by the Decider port |
| [`ocpp21j`](https://github.com/evcorehq/ocpp21j) | The Charging Station identity of OCPP-J 2.1 |

[`ocppcore`](https://github.com/evcorehq/ocppcore) comes in with the first
code that uses it. sqlc v1.31.1 is a build tool, not a dependency: CI checks
that `postgres/gen` is up to date.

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

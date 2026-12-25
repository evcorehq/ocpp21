// Package ocpp21 is the CSMS side of OCPP 2.1 as an embeddable Go library.
//
// OCPP 2.1 names the two actors the Charging Station and the Charging
// Station Management System (CSMS). This module does at the protocol level
// what the spec says a CSMS does, and nothing more: it answers the messages
// that a Charging Station initiates, sends the messages that a CSMS
// initiates, and keeps the protocol state that each Charging Station
// reports, including its device model. Business answers, such as whether an
// IdToken may charge, come from the CSMS that embeds the module. The module
// never invents them. It follows OCPP 2.1 Edition 2.
//
// # Bounded context
//
// OCPP 2.1 is its own bounded context. It shares no model with
// OCPP 1.6 or OCPP 2.0.1. The names of packages, types and functions are the
// words of the OCPP 2.1 spec, so reading the code should feel like reading
// the spec.
//
// # Building blocks
//
// The module builds on three primitive libraries and one shared piece:
//
//   - github.com/evcorehq/ocpp21types: the datatypes and enumerations.
//   - github.com/evcorehq/ocpp21messages: the messages.
//   - github.com/evcorehq/ocpp21j: OCPP-J 2.1, the JSON encoding (Part 4).
//   - github.com/evcorehq/ocppcore: the OCPP-J session mechanics, such as
//     the pending CALL of each direction and its timeout.
//
// The module holds no copy of a spec rule: each rule lives in the library of
// the spec part that states it.
//
// # Packages
//
// The domain packages chargingstation, transaction, devicemodel and events
// hold the model. The packages store, decider and events hold the ports.
// dispatch handles each message of a Charging Station, and session runs the
// messages of one connection. memstore is an in-memory adapter of the store
// port. The packages under grpc serve the APIs of the engine and ask the CSMS
// over gRPC. The README lists them all.
//
// # Errors
//
// The module never panics, logs or exits. Every fault is a returned error.
package ocpp21

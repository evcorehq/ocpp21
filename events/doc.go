// Package events holds the domain events of the OCPP 2.1 engine.
//
// Almost every fact that a Charging Station reports is one message, and the
// message says in the words of the spec what happened. So one event,
// [MessageReceived], carries the message and the answer to it, instead of one
// Go type for each message (ADR 0001). [Connected] and [Disconnected] tell
// about the connection, which no message does. [CallRefused] keeps a message
// that got a CALLERROR. A store keeps each event as a [Record].
//
// Proposal: events leave the engine through the outbox of the store, in the
// same database transaction as the change they describe, so an event is never
// lost and never sent for a change that did not happen (ADR 0019 in
// evcorehq/ocpp). The Events API (package grpc/events) reads them from there.
package events

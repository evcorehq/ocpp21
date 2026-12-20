// Package events holds the events port of the OCPP 2.1 engine.
//
// A domain event says what happened to an aggregate, in the words of OCPP
// 2.1: a Charging Station booted, a transaction started. The domain
// packages define their own events. This package defines only what every
// event has and the port that carries events out of the engine. The Events
// API of the engine is built on this port.
//
// Proposal: events leave the engine through the outbox of the store, in the
// same database transaction as the aggregate they describe, so an event is
// never lost and never sent for a change that did not happen (ADR 0019 in
// evcorehq/ocpp).
//
// The package imports only the standard library.
package events

import "context"

// Event is a domain event of the OCPP 2.1 engine.
//
// Proposal: the name is the event type in the Events API, such as
// "ChargingStationBooted".
type Event interface {
	// EventName returns the name of the event type.
	EventName() string
}

// Publisher sends events out of the engine.
//
// Publish returns an error when it cannot take the events. It never panics.
type Publisher interface {
	// Publish sends the events, in order.
	Publish(ctx context.Context, events ...Event) error
}

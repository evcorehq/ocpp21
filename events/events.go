// Package events holds the events port of OCPP 2.1 on the CSMS side.
//
// Proposal: every change to an aggregate produces domain events. The write
// side saves them with the aggregate, through the outbox of the store, and a
// [Publisher] sends them on to the Events API. The concrete events, named in
// the spec's words, come with the message handlers in M5. The M0 ADR
// confirms the shape of the port.
//
// The package imports only the standard library and the OCPP 2.1 primitive
// libraries.
package events

import (
	"context"

	"github.com/evcorehq/ocpp21j"
)

// Event is one domain event: a fact about one Charging Station.
type Event interface {
	// ChargingStation returns the identity of the Charging Station that the
	// event is about.
	ChargingStation() ocpp21j.ChargingStationIdentity
}

// Publisher is the events port. An adapter sends each event on, for
// example to the Events API. Publish returns an error when the event was
// not sent; the caller tries again later.
type Publisher interface {
	Publish(ctx context.Context, event Event) error
}

// Package store holds the store port of OCPP 2.1 on the CSMS side.
//
// The engine holds no state in memory between two messages. The in-memory
// adapter of the port is in package memstore. The core of the engine implements
// the port on the tables of its database ([ADR 0027] in evcorehq/ocpp).
//
// Proposal: every key is case-insensitive (Part 2, identifierString, and Part
// 4, section 3.1.1), so a store finds "CS001" and "cs001" as the same Charging
// Station. A save writes the change and its events in one atomic step; the
// events go to an outbox ([ADR 0019] in evcorehq/ocpp).
//
// A Charging Station is small, so the engine loads it, changes it and saves it.
// A transaction and a device model can hold thousands of messages, so the
// engine only adds to them.
//
// [ADR 0019]: https://github.com/evcorehq/ocpp/blob/main/docs/adr/0019-ddd-and-cqrs.md
// [ADR 0027]: https://github.com/evcorehq/ocpp/blob/main/docs/adr/0027-shared-data-model.md
package store

import (
	"context"
	"errors"

	"github.com/evcorehq/ocpp21/chargingstation"
	"github.com/evcorehq/ocpp21/events"
	"github.com/evcorehq/ocpp21j"
	"github.com/evcorehq/ocpp21messages/transactionevent"
	types "github.com/evcorehq/ocpp21types"
)

// ErrNotFound is returned when the store holds nothing with the given key.
var ErrNotFound = errors.New("store: not found")

// Store keeps what the Charging Stations reported.
type Store interface {
	// ChargingStation returns the Charging Station with the given identity,
	// or an error that wraps ErrNotFound.
	ChargingStation(
		ctx context.Context,
		identity ocpp21j.ChargingStationIdentity,
	) (chargingstation.ChargingStation, error)
	// SaveChargingStation saves the Charging Station, replacing the one with
	// the same identity, and the events.
	SaveChargingStation(
		ctx context.Context,
		station chargingstation.ChargingStation,
		saved ...events.Record,
	) error
	// SaveTransactionEvent adds the event to its transaction, as
	// transaction.Transaction.Record does, and saves the events. The first
	// event of a transaction creates it.
	SaveTransactionEvent(
		ctx context.Context,
		station ocpp21j.ChargingStationIdentity,
		event transactionevent.Request,
		saved ...events.Record,
	) error
	// SaveReport adds the reports to the device model of the Charging
	// Station, as devicemodel.Model.Report does, and saves the events.
	SaveReport(
		ctx context.Context,
		station ocpp21j.ChargingStationIdentity,
		reports []types.ReportDataType,
		saved ...events.Record,
	) error
	// SaveEvents saves events that change no other state.
	SaveEvents(ctx context.Context, saved ...events.Record) error
}

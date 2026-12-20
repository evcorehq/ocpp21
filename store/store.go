// Package store holds the store port of OCPP 2.1 on the CSMS side: one
// repository per aggregate.
//
// The engine holds no state in memory between two messages. It loads an
// aggregate from the store, applies a message, and saves it again. The
// in-memory adapter is in package memstore; the PostgreSQL adapter is in
// package postgres.
//
// Proposal: one repository per aggregate, with a Charging Station identity
// as the key. Identities are case-insensitive (Part 4, section 3.1.1), so a
// store finds "CS001" and "cs001" as the same Charging Station. A save
// writes the aggregate and its events in one atomic step; the events go to
// an outbox (ADR 0019 in evcorehq/ocpp). This is the write side of CQRS.
// The read models of the Data API come with the first message handler in
// M5. The M0 ADR confirms the port.
package store

import (
	"context"
	"errors"

	"github.com/evcorehq/ocpp21/chargingstation"
	"github.com/evcorehq/ocpp21/devicemodel"
	"github.com/evcorehq/ocpp21/events"
	"github.com/evcorehq/ocpp21/transaction"
	"github.com/evcorehq/ocpp21j"
	types "github.com/evcorehq/ocpp21types"
)

// ErrNotFound is returned when the store holds no aggregate with the given
// key.
var ErrNotFound = errors.New("store: not found")

// ChargingStations is the repository of the Charging Station aggregate.
type ChargingStations interface {
	// ChargingStation returns the Charging Station with the given identity,
	// or an error that wraps ErrNotFound.
	ChargingStation(
		ctx context.Context,
		identity ocpp21j.ChargingStationIdentity,
	) (chargingstation.ChargingStation, error)
	// SaveChargingStation saves the Charging Station, replacing the one with
	// the same identity, and its events, in one atomic step.
	SaveChargingStation(
		ctx context.Context,
		station chargingstation.ChargingStation,
		saved ...events.Event,
	) error
}

// Transactions is the repository of the Transaction aggregate.
type Transactions interface {
	// Transaction returns the transaction transactionId of the Charging
	// Station station, or an error that wraps ErrNotFound.
	Transaction(
		ctx context.Context,
		station ocpp21j.ChargingStationIdentity,
		transactionId types.IdentifierString36,
	) (transaction.Transaction, error)
	// SaveTransaction saves the transaction, replacing the one with the same
	// Charging Station and transactionId, and its events, in one atomic step.
	SaveTransaction(
		ctx context.Context,
		current transaction.Transaction,
		saved ...events.Event,
	) error
}

// DeviceModels is the repository of the device model of each Charging
// Station.
type DeviceModels interface {
	// DeviceModel returns the device model of the Charging Station station,
	// or an error that wraps ErrNotFound.
	DeviceModel(
		ctx context.Context,
		station ocpp21j.ChargingStationIdentity,
	) (devicemodel.Model, error)
	// SaveDeviceModel saves the device model, replacing the one of the same
	// Charging Station, and its events, in one atomic step.
	SaveDeviceModel(
		ctx context.Context,
		model devicemodel.Model,
		saved ...events.Event,
	) error
}

// Store is every repository of the engine.
type Store interface {
	ChargingStations
	Transactions
	DeviceModels
}

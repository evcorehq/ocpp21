// Package memstore is an in-memory adapter of the store port (decision D8).
//
// Use it in tests, and in projects that embed the engine and keep no state
// between two runs. It is safe for concurrent use. The engine itself keeps
// its state in PostgreSQL, through package postgres.
package memstore

import (
	"context"
	"fmt"
	"strings"
	"sync"

	"github.com/evcorehq/ocpp21/chargingstation"
	"github.com/evcorehq/ocpp21/devicemodel"
	"github.com/evcorehq/ocpp21/store"
	"github.com/evcorehq/ocpp21/transaction"
	"github.com/evcorehq/ocpp21j"
	types "github.com/evcorehq/ocpp21types"
)

// Store keeps every aggregate in memory. Build one with [New].
type Store struct {
	mutex        sync.Mutex
	stations     map[string]chargingstation.ChargingStation
	transactions map[transactionKey]transaction.Transaction
	models       map[string]devicemodel.Model
}

// transactionKey identifies a transaction: identifierString values are
// case-insensitive, so both parts are in lower case.
type transactionKey struct {
	station       string
	transactionId string
}

var _ store.Store = (*Store)(nil)

// New returns an empty Store.
func New() *Store {
	return &Store{
		mutex:        sync.Mutex{},
		stations:     map[string]chargingstation.ChargingStation{},
		transactions: map[transactionKey]transaction.Transaction{},
		models:       map[string]devicemodel.Model{},
	}
}

// ChargingStation implements [store.ChargingStations].
func (s *Store) ChargingStation(
	_ context.Context,
	identity ocpp21j.ChargingStationIdentity,
) (chargingstation.ChargingStation, error) {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	station, found := s.stations[stationKey(identity)]
	if !found {
		return chargingstation.ChargingStation{},
			notFound("charging station", identity.Value())
	}

	return station, nil
}

// SaveChargingStation implements [store.ChargingStations].
func (s *Store) SaveChargingStation(
	_ context.Context,
	station chargingstation.ChargingStation,
) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	s.stations[stationKey(station.Identity())] = station

	return nil
}

// Transaction implements [store.Transactions].
func (s *Store) Transaction(
	_ context.Context,
	station ocpp21j.ChargingStationIdentity,
	transactionId types.IdentifierString36,
) (transaction.Transaction, error) {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	current, found := s.transactions[newTransactionKey(station, transactionId)]
	if !found {
		return transaction.Transaction{},
			notFound("transaction", transactionId.Value())
	}

	return current, nil
}

// SaveTransaction implements [store.Transactions].
func (s *Store) SaveTransaction(
	_ context.Context,
	current transaction.Transaction,
) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	key := newTransactionKey(current.ChargingStation(), current.TransactionId())
	s.transactions[key] = current

	return nil
}

// DeviceModel implements [store.DeviceModels].
func (s *Store) DeviceModel(
	_ context.Context,
	station ocpp21j.ChargingStationIdentity,
) (devicemodel.Model, error) {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	model, found := s.models[stationKey(station)]
	if !found {
		return devicemodel.Model{}, notFound("device model", station.Value())
	}

	return model, nil
}

// SaveDeviceModel implements [store.DeviceModels]. A [devicemodel.Model] is
// a value, so a later change to the caller's Model does not change the
// saved one.
func (s *Store) SaveDeviceModel(
	_ context.Context,
	model devicemodel.Model,
) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	s.models[stationKey(model.ChargingStation())] = model

	return nil
}

func stationKey(identity ocpp21j.ChargingStationIdentity) string {
	return strings.ToLower(identity.Value())
}

func newTransactionKey(
	station ocpp21j.ChargingStationIdentity,
	transactionId types.IdentifierString36,
) transactionKey {
	return transactionKey{
		station:       stationKey(station),
		transactionId: strings.ToLower(transactionId.Value()),
	}
}

func notFound(what, key string) error {
	return fmt.Errorf("%w: %s %q", store.ErrNotFound, what, key)
}

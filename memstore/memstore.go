// Package memstore is an in-memory adapter of the store port.
//
// Use it in tests, and in projects that embed the engine and keep no state
// between two runs. It is safe for concurrent use. It also reads its state for
// the Data API (package grpc21/data of evcorehq/ocpp).
package memstore

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"sync"

	"github.com/evcorehq/ocpp21/chargingstation"
	"github.com/evcorehq/ocpp21/devicemodel"
	"github.com/evcorehq/ocpp21/events"
	"github.com/evcorehq/ocpp21/store"
	"github.com/evcorehq/ocpp21/transaction"
	"github.com/evcorehq/ocpp21j"
	"github.com/evcorehq/ocpp21messages/transactionevent"
	types "github.com/evcorehq/ocpp21types"
)

// notInList is the index of a transaction that a list does not hold.
const notInList = -1

// none is the number of transactions that a negative limit gives.
const none = 0

// Store keeps everything in memory. Build one with [New].
type Store struct {
	mutex    sync.Mutex
	stations map[string]chargingstation.ChargingStation
	// transactions holds the transactions of each Charging Station, in the
	// order of their first event.
	transactions map[string][]transaction.Transaction
	models       map[string]devicemodel.Model
	outbox       []events.Record
}

var _ store.Store = (*Store)(nil)

// New returns an empty Store.
func New() *Store {
	return &Store{
		mutex:        sync.Mutex{},
		stations:     map[string]chargingstation.ChargingStation{},
		transactions: map[string][]transaction.Transaction{},
		models:       map[string]devicemodel.Model{},
		outbox:       nil,
	}
}

// ChargingStation implements [store.Store].
func (s *Store) ChargingStation(
	_ context.Context,
	identity ocpp21j.ChargingStationIdentity,
) (chargingstation.ChargingStation, error) {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	station, found := s.stations[key(identity)]
	if !found {
		return chargingstation.ChargingStation{},
			notFound("charging station", identity.Value())
	}

	return station, nil
}

// SaveChargingStation implements [store.Store].
func (s *Store) SaveChargingStation(
	_ context.Context,
	station chargingstation.ChargingStation,
	saved ...events.Record,
) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	s.stations[key(station.Identity())] = station
	s.outbox = append(s.outbox, saved...)

	return nil
}

// SaveTransactionEvent implements [store.Store].
func (s *Store) SaveTransactionEvent(
	_ context.Context,
	station ocpp21j.ChargingStationIdentity,
	event transactionevent.Request,
	saved ...events.Record,
) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	transactionId := event.TransactionInfo().TransactionId()
	all := s.transactions[key(station)]

	index := find(all, transactionId)
	if index == notInList {
		index = len(all)
		all = append(all, transaction.New(station, transactionId))
	}

	all[index] = all[index].Record(event)
	s.transactions[key(station)] = all
	s.outbox = append(s.outbox, saved...)

	return nil
}

// SaveReport implements [store.Store].
func (s *Store) SaveReport(
	_ context.Context,
	station ocpp21j.ChargingStationIdentity,
	reports []types.ReportDataType,
	saved ...events.Record,
) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	s.models[key(station)] = s.models[key(station)].Report(reports...)
	s.outbox = append(s.outbox, saved...)

	return nil
}

// SaveEvents implements [store.Store].
func (s *Store) SaveEvents(_ context.Context, saved ...events.Record) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	s.outbox = append(s.outbox, saved...)

	return nil
}

// Transaction returns the transaction transactionId of the Charging Station,
// with its events, or an error that wraps [store.ErrNotFound].
func (s *Store) Transaction(
	_ context.Context,
	station ocpp21j.ChargingStationIdentity,
	transactionId types.IdentifierString36,
) (transaction.Transaction, error) {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	all := s.transactions[key(station)]

	index := find(all, transactionId)
	if index == notInList {
		return transaction.Transaction{},
			notFound("transaction", transactionId.Value())
	}

	return all[index], nil
}

// Transactions returns the transactions of the Charging Station that the CSMS
// heard of before the transaction with the id before, the newest first, and no
// more than limit: none for a negative one. A nil before starts with the newest
// one. An unknown before gives an error that wraps [store.ErrNotFound].
func (s *Store) Transactions(
	_ context.Context,
	station ocpp21j.ChargingStationIdentity,
	before *types.IdentifierString36,
	limit int,
) ([]transaction.Transaction, error) {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	older := slices.Clone(s.transactions[key(station)])

	if before != nil {
		index := find(older, *before)
		if index == notInList {
			return nil, notFound("transaction", before.Value())
		}

		older = older[:index]
	}

	slices.Reverse(older)

	return older[:min(max(limit, none), len(older))], nil
}

// Variables returns the device model of the Charging Station after the key,
// as [devicemodel.Model.Variables] does. It returns nothing, and no error,
// when the Charging Station reported none.
func (s *Store) Variables(
	_ context.Context,
	station ocpp21j.ChargingStationIdentity,
	after devicemodel.Key,
	limit int,
) ([]types.ReportDataType, error) {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	return s.models[key(station)].Variables(after, limit), nil
}

// Events returns a copy of the outbox: every saved event, in order.
func (s *Store) Events() []events.Record {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	return slices.Clone(s.outbox)
}

// find returns the index of the transaction in all, or notInList. A
// transactionId is an identifierString, so its case does not count.
func find(
	all []transaction.Transaction,
	transactionId types.IdentifierString36,
) int {
	return slices.IndexFunc(all, func(listed transaction.Transaction) bool {
		return strings.EqualFold(
			listed.TransactionId().Value(), transactionId.Value(),
		)
	})
}

func key(identity ocpp21j.ChargingStationIdentity) string {
	return strings.ToLower(identity.Value())
}

func notFound(what, name string) error {
	return fmt.Errorf("%w: %s %q", store.ErrNotFound, what, name)
}

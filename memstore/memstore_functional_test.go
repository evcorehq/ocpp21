//go:build !unit && !integration

package memstore_test

import (
	"errors"
	"fmt"
	"strings"
	"sync"
	"testing"

	"github.com/evcorehq/ocpp21/chargingstation"
	"github.com/evcorehq/ocpp21/devicemodel"
	"github.com/evcorehq/ocpp21/events"
	"github.com/evcorehq/ocpp21/memstore"
	"github.com/evcorehq/ocpp21/store"
	"github.com/evcorehq/ocpp21/transaction"
	"github.com/evcorehq/ocpp21j"
	types "github.com/evcorehq/ocpp21types"
)

const (
	stationIdentity = "CS001"
	otherCase       = "cs001"
	transactionName = "TX-1"
	stations        = 8
)

func identity(t *testing.T, value string) ocpp21j.ChargingStationIdentity {
	t.Helper()

	result, err := ocpp21j.NewChargingStationIdentity(value)
	if err != nil {
		t.Fatalf("NewChargingStationIdentity(%q): %v", value, err)
	}

	return result
}

func transactionId(t *testing.T, value string) types.IdentifierString36 {
	t.Helper()

	result, err := types.NewIdentifierString36(value)
	if err != nil {
		t.Fatalf("NewIdentifierString36(%q): %v", value, err)
	}

	return result
}

func TestChargingStation(t *testing.T) {
	t.Parallel()

	ctx := t.Context()
	memory := memstore.New()

	_, err := memory.ChargingStation(ctx, identity(t, stationIdentity))
	if !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("ChargingStation of an empty store: %v", err)
	}

	station, err := chargingstation.New(identity(t, stationIdentity)).Boot(
		types.ChargingStationType{}, types.RegistrationStatusEnumTypePending,
	)
	if err != nil {
		t.Fatalf("Boot: %v", err)
	}

	err = memory.SaveChargingStation(ctx, station)
	if err != nil {
		t.Fatalf("SaveChargingStation: %v", err)
	}

	got, err := memory.ChargingStation(ctx, identity(t, otherCase))
	if err != nil {
		t.Fatalf("ChargingStation in another case: %v", err)
	}

	status := got.RegistrationStatus()
	if status != types.RegistrationStatusEnumTypePending {
		t.Errorf("RegistrationStatus() = %q, want Pending", status)
	}
}

func TestTransaction(t *testing.T) {
	t.Parallel()

	ctx := t.Context()
	memory := memstore.New()

	station := identity(t, stationIdentity)
	txId := transactionId(t, transactionName)

	_, err := memory.Transaction(ctx, station, txId)
	if !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("Transaction of an empty store: %v", err)
	}

	ended, err := transaction.New(station, txId).Apply(
		types.TransactionEventEnumTypeEnded, types.Integer{},
	)
	if err != nil {
		t.Fatalf("Apply: %v", err)
	}

	err = memory.SaveTransaction(ctx, ended)
	if err != nil {
		t.Fatalf("SaveTransaction: %v", err)
	}

	got, err := memory.Transaction(
		ctx, identity(t, otherCase), transactionId(t, "tx-1"),
	)
	if err != nil {
		t.Fatalf("Transaction in another case: %v", err)
	}

	if !got.Ended() {
		t.Error("Ended() = false, want true")
	}

	_, err = memory.Transaction(ctx, identity(t, "CS002"), txId)
	if !errors.Is(err, store.ErrNotFound) {
		t.Errorf("Transaction of another Charging Station: %v", err)
	}
}

func TestDeviceModel(t *testing.T) {
	t.Parallel()

	ctx := t.Context()
	memory := memstore.New()

	_, err := memory.DeviceModel(ctx, identity(t, stationIdentity))
	if !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("DeviceModel of an empty store: %v", err)
	}

	model := devicemodel.New(identity(t, stationIdentity)).Report(
		types.ComponentType{}, types.VariableType{},
	)

	err = memory.SaveDeviceModel(ctx, model)
	if err != nil {
		t.Fatalf("SaveDeviceModel: %v", err)
	}

	got, err := memory.DeviceModel(ctx, identity(t, otherCase))
	if err != nil {
		t.Fatalf("DeviceModel in another case: %v", err)
	}

	if got.Len() != model.Len() {
		t.Errorf("Len() = %d, want %d", got.Len(), model.Len())
	}
}

// booted is a domain event for the outbox test.
type booted struct{}

func (booted) EventName() string { return "ChargingStationBooted" }

// ended is a domain event for the outbox test.
type ended struct{}

func (ended) EventName() string { return "TransactionEnded" }

// reported is a domain event for the outbox test.
type reported struct{}

func (reported) EventName() string { return "DeviceModelReported" }

func TestEvents_KeepsOrder(t *testing.T) {
	t.Parallel()

	ctx := t.Context()
	memory := memstore.New()
	station := identity(t, stationIdentity)
	started := transaction.New(station, transactionId(t, transactionName))

	errs := []error{
		memory.SaveChargingStation(ctx, chargingstation.New(station), booted{}),
		memory.SaveTransaction(ctx, started, ended{}),
		memory.SaveDeviceModel(ctx, devicemodel.New(station), reported{}),
	}

	err := errors.Join(errs...)
	if err != nil {
		t.Fatalf("save: %v", err)
	}

	const want = "ChargingStationBooted TransactionEnded DeviceModelReported"
	if got := eventNames(memory.Events()); got != want {
		t.Errorf("Events() = %q, want %q", got, want)
	}

	copied := memory.Events()
	clear(copied)

	if got := eventNames(memory.Events()); got != want {
		t.Errorf("Events() after a change to a copy = %q, want %q", got, want)
	}
}

func eventNames(saved []events.Event) string {
	names := make([]string, len(saved))
	for index, event := range saved {
		names[index] = event.EventName()
	}

	return strings.Join(names, " ")
}

func TestConcurrentUse(t *testing.T) {
	t.Parallel()

	memory := memstore.New()

	var group sync.WaitGroup

	for index := range stations {
		station := chargingstation.New(
			identity(t, fmt.Sprintf("CS%03d", index)),
		)

		group.Go(func() {
			saveAndLoad(t, memory, station)
		})
	}

	group.Wait()
}

func saveAndLoad(
	t *testing.T,
	memory *memstore.Store,
	station chargingstation.ChargingStation,
) {
	t.Helper()

	err := memory.SaveChargingStation(t.Context(), station)
	if err != nil {
		t.Errorf("SaveChargingStation: %v", err)
	}

	_, err = memory.ChargingStation(t.Context(), station.Identity())
	if err != nil {
		t.Errorf("ChargingStation: %v", err)
	}
}

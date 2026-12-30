//go:build !unit && !integration

package memstore_test

import (
	"errors"
	"fmt"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/evcorehq/ocpp21/chargingstation"
	"github.com/evcorehq/ocpp21/events"
	"github.com/evcorehq/ocpp21/internal/testutil"
	"github.com/evcorehq/ocpp21/memstore"
	"github.com/evcorehq/ocpp21/store"
	"github.com/evcorehq/ocpp21j"
	"github.com/evcorehq/ocpp21messages/notifyreport"
	"github.com/evcorehq/ocpp21messages/transactionevent"
	types "github.com/evcorehq/ocpp21types"
)

const (
	stationId = "CS001"
	otherCase = "cs001"
	writers   = 8
	all       = 100
	one       = 1
	twice     = 2
	first     = "T1"
	second    = "T2"
	notFound  = "got %v, want ErrNotFound"
	wrong     = "got %v, %v"
)

// record returns an event for the outbox.
func record() events.Record {
	return events.Record{
		Identity:   ocpp21j.ChargingStationIdentity{},
		Event:      events.Connected{Subprotocol: "ocpp2.1"},
		ReceivedAt: time.Time{},
	}
}

func event(t *testing.T, name string, seqNo int) transactionevent.Request {
	t.Helper()

	return testutil.Request[transactionevent.Request](t, fmt.Sprintf(
		`{"eventType":"Updated","seqNo":%d,"timestamp":"2026-12-25T10:00:00Z",
		"triggerReason":"Trigger","transactionInfo":{"transactionId":%q}}`,
		seqNo, name))
}

func transactionId(t *testing.T, name string) types.IdentifierString36 {
	t.Helper()

	made, err := types.NewIdentifierString36(name)
	testutil.NoError(t, err)

	return made
}

// Every key is case-insensitive.
func TestStore_chargingStation(t *testing.T) {
	t.Parallel()

	memory := memstore.New()

	_, err := memory.ChargingStation(
		t.Context(), testutil.Identity(t, stationId),
	)
	if !errors.Is(err, store.ErrNotFound) {
		t.Errorf(notFound, err)
	}

	station := chargingstation.New(testutil.Identity(t, stationId))

	err = memory.SaveChargingStation(t.Context(), station, record())
	testutil.NoError(t, err)

	found, err := memory.ChargingStation(
		t.Context(), testutil.Identity(t, otherCase),
	)
	if err != nil || found.Identity() != station.Identity() {
		t.Errorf(wrong, found, err)
	}
}

func TestStore_report(t *testing.T) {
	t.Parallel()

	memory := memstore.New()
	report := testutil.Request[notifyreport.Request](t, `{"requestId":1,
		"seqNo":0,"generatedAt":"2026-12-25T10:00:00Z","reportData":[{
		"component":{"name":"C"},"variable":{"name":"V"},
		"variableAttribute":[{"value":"1"}]}]}`)

	err := memory.SaveReport(t.Context(), testutil.Identity(t, stationId),
		report.ReportData(), record())
	testutil.NoError(t, err)

	found, err := memory.Variables(
		t.Context(), testutil.Identity(t, otherCase), "", all,
	)
	if err != nil || len(found) != one {
		t.Errorf(wrong, found, err)
	}
}

func TestStore_transactions(t *testing.T) {
	t.Parallel()

	memory := memstore.New()
	identity := testutil.Identity(t, stationId)

	names := []string{first, second, "t1", "T3"}
	for seqNo, id := range names {
		testutil.NoError(t, memory.SaveTransactionEvent(
			t.Context(), identity, event(t, id, seqNo), record(),
		))
	}

	found, err := memory.Transaction(
		t.Context(), testutil.Identity(t, otherCase), transactionId(t, "t1"),
	)
	if err != nil || len(found.Updated()) != twice {
		t.Errorf("T1: got %v, %v", found, err)
	}

	if saved := len(memory.Events()); saved != len(names) {
		t.Errorf("the outbox has %d events, want %d", saved, len(names))
	}
}

func TestStore_olderTransactions(t *testing.T) {
	t.Parallel()

	memory := memstore.New()
	identity := testutil.Identity(t, stationId)

	for seqNo, id := range []string{first, second, "T3"} {
		testutil.NoError(t, memory.SaveTransactionEvent(
			t.Context(), identity, event(t, id, seqNo),
		))
	}

	before := transactionId(t, "t3")

	older, err := memory.Transactions(t.Context(), identity, &before, one)
	testutil.NoError(t, err)

	found := make([]string, len(older))
	for index, listed := range older {
		found[index] = listed.TransactionId().Value()
	}

	if !slices.Equal(found, []string{second}) {
		t.Errorf("before T3: got %v, want T2", found)
	}

	older, err = memory.Transactions(t.Context(), identity, nil, -one)
	testutil.NoError(t, err)

	for _, listed := range older {
		t.Errorf("negative limit: got %s", listed.TransactionId())
	}
}

func TestStore_unknownTransaction(t *testing.T) {
	t.Parallel()

	memory := memstore.New()
	identity := testutil.Identity(t, stationId)
	unknown := transactionId(t, "T9")

	_, err := memory.Transaction(t.Context(), identity, unknown)
	if !errors.Is(err, store.ErrNotFound) {
		t.Errorf(notFound, err)
	}

	_, err = memory.Transactions(t.Context(), identity, &unknown, all)
	if !errors.Is(err, store.ErrNotFound) {
		t.Errorf(notFound, err)
	}
}

func TestStore_concurrentUse(t *testing.T) {
	t.Parallel()

	var group sync.WaitGroup

	memory := memstore.New()
	identity := testutil.Identity(t, stationId)

	for seqNo := range writers {
		saved := event(t, first, seqNo)

		group.Go(func() {
			err := errors.Join(
				memory.SaveEvents(t.Context(), record()),
				memory.SaveTransactionEvent(t.Context(), identity, saved),
			)
			if err != nil {
				t.Error(err)
			}
		})
	}

	group.Wait()

	found, err := memory.Transaction(
		t.Context(), identity, transactionId(t, first),
	)
	if err != nil || len(found.Updated()) != writers ||
		len(memory.Events()) != writers {
		t.Errorf(wrong, found, err)
	}
}

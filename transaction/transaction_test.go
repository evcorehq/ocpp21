//go:build !functional && !integration

package transaction_test

import (
	"errors"
	"testing"

	"github.com/evcorehq/ocpp21/transaction"
	"github.com/evcorehq/ocpp21j"
	types "github.com/evcorehq/ocpp21types"
)

const (
	stationIdentity = "CS001"
	transactionId   = "TX-1"
	firstSeqNo      = 0
	middleSeqNo     = 1
	highestSeqNo    = 2
)

func newTransaction(t *testing.T) transaction.Transaction {
	t.Helper()

	station, err := ocpp21j.NewChargingStationIdentity(stationIdentity)
	if err != nil {
		t.Fatalf("NewChargingStationIdentity: %v", err)
	}

	id, err := types.NewIdentifierString36(transactionId)
	if err != nil {
		t.Fatalf("NewIdentifierString36: %v", err)
	}

	return transaction.New(station, id)
}

func seqNo(t *testing.T, value int) types.Integer {
	t.Helper()

	integer, err := types.NewInteger(value)
	if err != nil {
		t.Fatalf("NewInteger(%d): %v", value, err)
	}

	return integer
}

func TestNew(t *testing.T) {
	t.Parallel()

	current := newTransaction(t)

	if got := current.ChargingStation().Value(); got != stationIdentity {
		t.Errorf("ChargingStation() = %q, want %q", got, stationIdentity)
	}

	if got := current.TransactionId().Value(); got != transactionId {
		t.Errorf("TransactionId() = %q, want %q", got, transactionId)
	}

	if got := current.SeqNo(); got != (types.Integer{}) {
		t.Errorf("SeqNo() = %s, want 0", got)
	}

	if current.Ended() {
		t.Error("Ended() = true for a new transaction")
	}
}

func TestApply_KeepsHighestSeqNo(t *testing.T) {
	t.Parallel()

	current := newTransaction(t)
	events := []struct {
		eventType types.TransactionEventEnumType
		seqNo     int
	}{
		{eventType: types.TransactionEventEnumTypeStarted, seqNo: firstSeqNo},
		{eventType: types.TransactionEventEnumTypeUpdated, seqNo: highestSeqNo},
		{eventType: types.TransactionEventEnumTypeUpdated, seqNo: middleSeqNo},
	}

	for _, event := range events {
		var err error

		current, err = current.Apply(event.eventType, seqNo(t, event.seqNo))
		if err != nil {
			t.Fatalf("Apply(%s, %d): %v", event.eventType, event.seqNo, err)
		}
	}

	if got := current.SeqNo(); got != seqNo(t, highestSeqNo) {
		t.Errorf("SeqNo() = %s, want %d", got, highestSeqNo)
	}

	if current.Ended() {
		t.Error("Ended() = true before an Ended event")
	}
}

func TestApply_Ended(t *testing.T) {
	t.Parallel()

	before := newTransaction(t)

	after, err := before.Apply(
		types.TransactionEventEnumTypeEnded, seqNo(t, highestSeqNo),
	)
	if err != nil {
		t.Fatalf("Apply: %v", err)
	}

	if !after.Ended() {
		t.Error("Ended() = false after an Ended event")
	}

	if before.Ended() {
		t.Error("Apply changed the original transaction")
	}
}

func TestApply_InvalidEventType(t *testing.T) {
	t.Parallel()

	current, err := newTransaction(t).Apply(
		types.TransactionEventEnumType("Paused"), seqNo(t, highestSeqNo),
	)
	if !errors.Is(err, transaction.ErrInvalidEventType) {
		t.Fatalf("Apply error = %v, want ErrInvalidEventType", err)
	}

	if got := current.SeqNo(); got != (types.Integer{}) {
		t.Errorf("SeqNo() = %s, want 0 after a refused event", got)
	}
}

//go:build !functional && !integration

package transaction_test

import (
	"encoding/json"
	"fmt"
	"slices"
	"testing"

	"github.com/evcorehq/ocpp21/transaction"
	"github.com/evcorehq/ocpp21j"
	"github.com/evcorehq/ocpp21messages/transactionevent"
	types "github.com/evcorehq/ocpp21types"
)

// updated is the eventType of most events.
const updated = "Updated"

func event(t *testing.T, eventType string, seqNo int) transactionevent.Request {
	t.Helper()

	request, err := ocpp21j.DecodeRequest[transactionevent.Request](
		json.RawMessage(fmt.Sprintf(`{"eventType":%q,"seqNo":%d,
			"timestamp":"2026-12-25T10:00:00Z","triggerReason":"Trigger",
			"transactionInfo":{"transactionId":"T1"}}`, eventType, seqNo)),
	)
	if err != nil {
		t.Fatal(err)
	}

	return request
}

// text returns the eventType and the seqNo of each event.
func text(events ...transactionevent.Request) []string {
	found := make([]string, len(events))
	for index, given := range events {
		found[index] = string(given.EventType()) + " " + given.SeqNo().String()
	}

	return found
}

// The events of a transaction can come in any order, and more than once.
func TestTransaction_Record(t *testing.T) {
	t.Parallel()

	const start, second, third, end = 0, 1, 2, 3

	transactionId, err := types.NewIdentifierString36("T1")
	if err != nil {
		t.Fatal(err)
	}

	current := transaction.New(
		ocpp21j.ChargingStationIdentity{}, transactionId,
	)
	for _, given := range []transactionevent.Request{
		event(t, updated, third), event(t, "Ended", end),
		event(t, updated, second), event(t, updated, third),
		event(t, "Started", start),
	} {
		current = current.Record(given)
	}

	started, _ := current.Started()
	ended, _ := current.Ended()

	got := text(append(current.Updated(), started, ended)...)
	want := []string{"Updated 1", "Updated 2", "Started 0", "Ended 3"}

	if !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

// Record returns a new transaction.
func TestTransaction_Record_value(t *testing.T) {
	t.Parallel()

	const seqNo = 1

	empty := transaction.New(
		ocpp21j.ChargingStationIdentity{}, types.IdentifierString36{},
	)
	first := empty.Record(event(t, updated, seqNo))
	_ = first.Record(event(t, updated, seqNo+seqNo))

	_, started := empty.Started()
	_, ended := empty.Ended()

	if started || ended || empty.Updated() != nil ||
		len(first.Updated()) != seqNo ||
		first.ChargingStation() != empty.ChargingStation() {
		t.Errorf("Record changed %v or %v", empty, first)
	}
}

package transaction

import (
	"cmp"
	"maps"
	"slices"

	"github.com/evcorehq/ocpp21j"
	"github.com/evcorehq/ocpp21messages/transactionevent"
	types "github.com/evcorehq/ocpp21types"
)

// Transaction is the Transaction aggregate: one transaction of one Charging
// Station, as the CSMS knows it. It is a value: each change returns a new
// Transaction. Build one with [New].
type Transaction struct {
	station       ocpp21j.ChargingStationIdentity
	transactionId types.IdentifierString36
	started       *transactionevent.Request
	ended         *transactionevent.Request
	updated       map[int32]transactionevent.Request
}

// New returns the transaction transactionId of the Charging Station station,
// before any event.
func New(
	station ocpp21j.ChargingStationIdentity,
	transactionId types.IdentifierString36,
) Transaction {
	return Transaction{
		station:       station,
		transactionId: transactionId,
		started:       nil,
		ended:         nil,
		updated:       nil,
	}
}

// ChargingStation returns the identity of the Charging Station that runs the
// transaction.
func (t Transaction) ChargingStation() ocpp21j.ChargingStationIdentity {
	return t.station
}

// TransactionId returns the transactionId that the Charging Station gave the
// transaction.
func (t Transaction) TransactionId() types.IdentifierString36 {
	return t.transactionId
}

// Record returns the transaction after one TransactionEventRequest. An event
// that comes again replaces the one with the same eventType and seqNo. The
// caller gives only events of this transaction.
func (t Transaction) Record(event transactionevent.Request) Transaction {
	switch event.EventType() {
	case types.TransactionEventEnumTypeStarted:
		t.started = &event
	case types.TransactionEventEnumTypeEnded:
		t.ended = &event
	case types.TransactionEventEnumTypeUpdated:
		fallthrough
	default:
		updated := maps.Clone(t.updated)
		if updated == nil {
			updated = make(map[int32]transactionevent.Request)
		}

		updated[event.SeqNo().Value()] = event
		t.updated = updated
	}

	return t
}

// Started returns the event with eventType Started, and false when the CSMS
// has not received it.
func (t Transaction) Started() (transactionevent.Request, bool) {
	return optional(t.started)
}

// Ended returns the event with eventType Ended, and false while the
// transaction runs.
func (t Transaction) Ended() (transactionevent.Request, bool) {
	return optional(t.ended)
}

// Updated returns the events with eventType Updated, ordered by seqNo.
func (t Transaction) Updated() []transactionevent.Request {
	return slices.SortedFunc(
		maps.Values(t.updated),
		func(a, b transactionevent.Request) int {
			return cmp.Compare(a.SeqNo().Value(), b.SeqNo().Value())
		},
	)
}

func optional(
	event *transactionevent.Request,
) (transactionevent.Request, bool) {
	if event == nil {
		return transactionevent.Request{}, false
	}

	return *event, true
}

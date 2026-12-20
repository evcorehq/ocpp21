package transaction

import (
	"errors"
	"fmt"

	"github.com/evcorehq/ocpp21j"
	types "github.com/evcorehq/ocpp21types"
)

// ErrInvalidEventType is returned by [Transaction.Apply] when the event type
// is not a value of TransactionEventEnumType.
var ErrInvalidEventType = errors.New("transaction: invalid event type")

// Transaction is the Transaction aggregate: one transaction of one Charging
// Station, as the CSMS knows it. It is a value: each change returns a new
// Transaction. Build one with [New].
type Transaction struct {
	station       ocpp21j.ChargingStationIdentity
	transactionId types.IdentifierString36
	seqNo         types.Integer
	ended         bool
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
		seqNo:         types.Integer{},
		ended:         false,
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

// SeqNo returns the highest seqNo of the events applied so far. It is 0
// before the first event.
func (t Transaction) SeqNo() types.Integer {
	return t.seqNo
}

// Ended reports whether an event of type Ended has been applied.
func (t Transaction) Ended() bool {
	return t.ended
}

// Apply returns the transaction after one TransactionEventRequest: its
// eventType and its seqNo. Events may arrive out of order after the Charging
// Station was offline, so SeqNo keeps the highest value. On an error, Apply
// returns t unchanged.
func (t Transaction) Apply(
	eventType types.TransactionEventEnumType,
	seqNo types.Integer,
) (Transaction, error) {
	if !eventType.IsValid() {
		return t, fmt.Errorf("%w: %q", ErrInvalidEventType, string(eventType))
	}

	if seqNo.Value() > t.seqNo.Value() {
		t.seqNo = seqNo
	}

	if eventType == types.TransactionEventEnumTypeEnded {
		t.ended = true
	}

	return t, nil
}

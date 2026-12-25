//go:build !functional && !integration

package transaction_test

import (
	"encoding/json"
	"fmt"

	"github.com/evcorehq/ocpp21/transaction"
	"github.com/evcorehq/ocpp21j"
	"github.com/evcorehq/ocpp21messages/transactionevent"
)

// A Charging Station that was offline reports the end of a transaction before
// the CSMS knows its start.
func ExampleTransaction() {
	identity, err := ocpp21j.NewChargingStationIdentity("CS001")
	if err != nil {
		fmt.Println(err)

		return
	}

	event, err := ocpp21j.DecodeRequest[transactionevent.Request](
		json.RawMessage(`{"eventType":"Ended","seqNo":7,"offline":true,
			"timestamp":"2026-12-25T10:00:00Z","triggerReason":"EVDeparted",
			"transactionInfo":{"transactionId":"T1"}}`),
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	transactionId := event.TransactionInfo().TransactionId()
	current := transaction.New(identity, transactionId).Record(event)

	_, started := current.Started()
	_, ended := current.Ended()
	fmt.Println(current.TransactionId(), started, ended)
	// Output: T1 false true
}

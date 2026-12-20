//go:build !functional && !integration

package transaction_test

import (
	"fmt"

	"github.com/evcorehq/ocpp21/transaction"
	"github.com/evcorehq/ocpp21j"
	types "github.com/evcorehq/ocpp21types"
)

// A transaction starts and ends (functional block E).
func ExampleTransaction_Apply() {
	station, err := ocpp21j.NewChargingStationIdentity("CS001")
	if err != nil {
		fmt.Println(err)

		return
	}

	transactionId, err := types.NewIdentifierString36("TX-1")
	if err != nil {
		fmt.Println(err)

		return
	}

	current := transaction.New(station, transactionId)

	for value, eventType := range []types.TransactionEventEnumType{
		types.TransactionEventEnumTypeStarted,
		types.TransactionEventEnumTypeEnded,
	} {
		seqNo, err := types.NewInteger(value)
		if err != nil {
			fmt.Println(err)

			return
		}

		current, err = current.Apply(eventType, seqNo)
		if err != nil {
			fmt.Println(err)

			return
		}
	}

	fmt.Println(current.TransactionId(), current.SeqNo(), current.Ended())
	// Output: TX-1 1 true
}

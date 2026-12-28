//go:build !unit && !integration

package credentials_test

import (
	"context"
	"fmt"

	"github.com/evcorehq/ocpp21/credentials"
	"github.com/evcorehq/ocpp21j"
)

// printStore prints each change that the station refused. A real store keeps
// the changes in a database.
type printStore struct {
	credentials.Store
}

func (printStore) Discard(
	_ context.Context,
	_ ocpp21j.ChargingStationIdentity,
	messageId string,
) error {
	fmt.Println("discard", messageId)

	return nil
}

// End a change with the answer of the Charging Station.
func ExampleAnswered() {
	identity, err := ocpp21j.NewChargingStationIdentity("CS001")
	if err != nil {
		fmt.Println(err)

		return
	}

	answer, err := ocpp21j.Parse([]byte(`[3,"19223201",{"status":"Rejected"}]`))
	if err != nil {
		fmt.Println(err)

		return
	}

	answered := credentials.Answered(printStore{Store: nil})

	err = answered(
		context.Background(), identity,
		ocpp21j.ActionSetNetworkProfile, "19223201", answer,
	)
	fmt.Println(err)
	// Output:
	// discard 19223201
	// <nil>
}

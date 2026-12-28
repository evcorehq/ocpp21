//go:build !functional && !integration

package ocpp21_test

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/evcorehq/ocpp21/dispatch"
	"github.com/evcorehq/ocpp21/memstore"
	"github.com/evcorehq/ocpp21j"
)

// Example runs the engine for one message, without a network: a Charging
// Station reports the status of a connector, the Dispatcher saves it with its
// event and answers.
func Example() {
	ctx := context.Background()
	store := memstore.New()

	// StatusNotification needs no business answer, so no Decider. When Now
	// is nil, the Dispatcher uses the clock of the computer.
	dispatcher := dispatch.New(dispatch.Config{
		Store: store, Decider: nil, Now: nil,
	})

	identity, err := ocpp21j.NewChargingStationIdentity("CS001")
	if err != nil {
		fmt.Println(err)

		return
	}

	message, err := ocpp21j.Parse([]byte(
		`[2,"19223201","StatusNotification",{"evseId":1,"connectorId":1,` +
			`"connectorStatus":"Available",` +
			`"timestamp":"2026-12-28T10:00:00Z"}]`,
	))
	if err != nil {
		fmt.Println(err)

		return
	}

	call, isCall := message.(ocpp21j.Call)
	if !isCall {
		return
	}

	answer, err := dispatcher.HandleCall(ctx, identity, call)
	if err != nil {
		fmt.Println(err)

		return
	}

	text, err := json.Marshal(answer)
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println(string(text))

	for _, record := range store.Events() {
		fmt.Println(record.Event.EventName())
	}
	// Output:
	// [3,"19223201",{}]
	// StatusNotification
}

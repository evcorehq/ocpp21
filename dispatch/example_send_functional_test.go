//go:build !unit && !integration

package dispatch_test

import (
	"context"
	"fmt"

	"github.com/evcorehq/ocpp21/dispatch"
	"github.com/evcorehq/ocpp21/memstore"
	"github.com/evcorehq/ocpp21j"
)

// A station streams a Variable (use case N11). A SEND message gets no answer,
// and the store has its event.
func ExampleDispatcher_HandleSend() {
	memory := memstore.New()
	dispatcher := dispatch.New(dispatch.Config{Store: memory})

	identity, err := ocpp21j.NewChargingStationIdentity("CS001")
	if err != nil {
		fmt.Println(err)

		return
	}

	message, err := ocpp21j.Parse([]byte(
		`[6,"19223201","NotifyPeriodicEventStream",{"id":1,"pending":0,` +
			`"basetime":"2026-12-25T10:00:00Z","data":[{"t":0,"v":"230"}]}]`,
	))
	if err != nil {
		fmt.Println(err)

		return
	}

	send, ok := message.(ocpp21j.Send)
	if !ok {
		return
	}

	err = dispatcher.HandleSend(context.Background(), identity, send)
	if err != nil {
		fmt.Println(err)

		return
	}

	for _, record := range memory.Events() {
		fmt.Println(record.Identity, record.Event.EventName())
	}
	// Output: CS001 NotifyPeriodicEventStream
}

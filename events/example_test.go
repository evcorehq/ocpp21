//go:build !functional && !integration

package events_test

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/evcorehq/ocpp21/events"
	"github.com/evcorehq/ocpp21j"
)

// Read a Record of the outbox. A type switch gives the values of each event.
func ExampleRecord() {
	identity, err := ocpp21j.NewChargingStationIdentity("CS001")
	if err != nil {
		fmt.Println(err)

		return
	}

	record := events.Record{
		Identity: identity,
		Event: events.MessageReceived{
			Action:   ocpp21j.ActionHeartbeat,
			Request:  json.RawMessage(`{}`),
			Response: json.RawMessage(`{"currentTime":"2026-12-28T10:00:00Z"}`),
		},
		ReceivedAt: time.Now(),
	}

	fmt.Println(record.Identity, record.Event.EventName())

	switch event := record.Event.(type) {
	case events.MessageReceived:
		fmt.Println(string(event.Response))
	case events.CallRefused:
		fmt.Println(event.ErrorCode)
	default:
		// Connected and Disconnected are of the connection.
	}
	// Output:
	// CS001 Heartbeat
	// {"currentTime":"2026-12-28T10:00:00Z"}
}

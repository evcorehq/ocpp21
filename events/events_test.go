//go:build !functional && !integration

package events_test

import (
	"testing"

	"github.com/evcorehq/ocpp21/events"
	"github.com/evcorehq/ocpp21j"
)

// normal is the close code of a connection that did its job.
const normal = 1000

func TestEvent_EventName(t *testing.T) {
	t.Parallel()

	for want, event := range map[string]events.Event{
		"Connected":    events.Connected{Subprotocol: "ocpp2.1"},
		"Disconnected": events.Disconnected{Code: normal, Reason: ""},
		"NotifyEvent": events.MessageReceived{
			Action: ocpp21j.ActionNotifyEvent, Request: nil, Response: nil,
		},
		"CallRefused": events.CallRefused{
			Action: ocpp21j.ActionHeartbeat, MessageId: ocpp21j.MessageId{},
			ErrorCode:        ocpp21j.ErrorCodeProtocolError,
			ErrorDescription: "", Payload: nil,
		},
	} {
		if got := event.EventName(); got != want {
			t.Errorf("EventName() = %q, want %q", got, want)
		}
	}
}

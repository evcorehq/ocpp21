//go:build !functional && !integration

package dispatch

import (
	"maps"
	"slices"
	"testing"

	"github.com/evcorehq/ocpp21j"
)

// OCPP 2.1 has 91 messages. The CSMS takes each one of a Charging Station, or
// checks the request and the response of each one that it sends (Part 2,
// Generic Requirements, FR.06). DataTransfer goes both ways, and
// NotifyPeriodicEventStream is a SEND.
func TestDispatcher_everyMessage(t *testing.T) {
	t.Parallel()

	const messages = 91

	found := map[ocpp21j.Action]bool{
		ocpp21j.ActionNotifyPeriodicEventStream: true,
	}

	for action := range handlers() {
		found[action] = true
	}

	for action := range callChecks() {
		if found[action] && action != ocpp21j.ActionDataTransfer {
			t.Errorf("%s: goes one way only", action)
		}

		found[action] = true
	}

	if len(found) != messages {
		t.Errorf("%d messages, want %d", len(found), messages)
	}

	requests := slices.Sorted(maps.Keys(callChecks()))
	responses := slices.Sorted(maps.Keys(responseChecks()))

	if !slices.Equal(requests, responses) {
		t.Errorf("requests %v, responses %v", requests, responses)
	}
}

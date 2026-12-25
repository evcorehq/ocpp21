//go:build !functional && !integration

package dispatch_test

import (
	"encoding/json"
	"errors"
	"testing"

	"github.com/evcorehq/ocpp21/dispatch"
	"github.com/evcorehq/ocpp21/internal/testutil"
	"github.com/evcorehq/ocpp21j"
)

// commands returns every message that the Command API sends.
func commands() []ocpp21j.Action {
	return []ocpp21j.Action{
		ocpp21j.ActionGetInstalledCertificateIds,
	}
}

// Part 2, Generic Requirements, FR.06: each response of the Charging Station
// is checked against the spec.
func TestCheckResponse_sample(t *testing.T) {
	t.Parallel()

	for _, action := range commands() {
		t.Run(action.String(), func(t *testing.T) {
			t.Parallel()

			sample := testutil.Payload(t, "..", action.String()+"Response")

			testutil.NoError(t, dispatch.CheckResponse(action, sample.Full))
			testutil.NoError(t, dispatch.CheckResponse(action, sample.Minimal))
		})
	}
}

func TestCheckResponse_unknownField(t *testing.T) {
	t.Parallel()

	for _, action := range commands() {
		err := dispatch.CheckResponse(
			action, json.RawMessage(`{"unknownField":1}`),
		)

		_, ok := errors.AsType[*ocpp21j.PayloadError](err)
		if !ok {
			t.Errorf("CheckResponse of %s: %v, want a PayloadError",
				action, err)
		}
	}
}

// The CSMS does not send Heartbeat, so its response is not checked.
func TestCheckResponse_otherAction(t *testing.T) {
	t.Parallel()

	err := dispatch.CheckResponse(
		ocpp21j.ActionHeartbeat, json.RawMessage(`{"unknownField":1}`),
	)
	if err != nil {
		t.Errorf("CheckResponse: %v, want nil", err)
	}
}

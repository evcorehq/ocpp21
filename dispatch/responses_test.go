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

// Part 2, Generic Requirements, FR.06: each response of the Charging Station
// is checked against the spec.
func TestCheckResponse_sample(t *testing.T) {
	t.Parallel()

	action := ocpp21j.ActionGetInstalledCertificateIds
	sample := testutil.Payload(t, "..", action.String()+"Response")

	testutil.NoError(t, dispatch.CheckResponse(action, sample.Full))
	testutil.NoError(t, dispatch.CheckResponse(action, sample.Minimal))
}

// The response to a signed CALL is checked as the one to its normal message
// (Part 4, section 7.2).
func TestCheckResponse_signed(t *testing.T) {
	t.Parallel()

	err := dispatch.CheckResponse("Reset-Signed", json.RawMessage(`{}`))

	_, ok := errors.AsType[*ocpp21j.PayloadError](err)
	if !ok {
		t.Errorf("CheckResponse: %v, want a PayloadError", err)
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

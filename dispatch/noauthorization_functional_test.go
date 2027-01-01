//go:build !unit && !integration

package dispatch_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/evcorehq/ocpp21j"
	"github.com/evcorehq/ocpp21messages/transactionevent"
	types "github.com/evcorehq/ocpp21types"
)

// brokenData is a CSMS that answers a TransactionEventRequest with customData
// that is not JSON.
type brokenData struct {
	csms
}

func (brokenData) TransactionEvent(
	context.Context, ocpp21j.ChargingStationIdentity, transactionevent.Request,
) (transactionevent.Response, error) {
	vendor, err := types.NewString255("com.example")
	if err != nil {
		return transactionevent.Response{}, err
	}

	data := types.NewCustomDataType(types.CustomDataTypeFields{
		VendorId:   vendor,
		Properties: map[string]json.RawMessage{"x": json.RawMessage("{")},
	})

	var fields transactionevent.ResponseFields

	fields.CustomData = &data

	return transactionevent.NewResponse(fields)
}

// An idToken of type NoAuthorization is accepted whatever the Decider answers
// (C02.FR.02). The fault of the Decider still reaches the caller.
func TestDispatcher_noAuthorizationWithBrokenAnswer(t *testing.T) {
	t.Parallel()

	got, err := newFixture(brokenData{csms: csms{}}).handle(
		t, ocpp21j.ActionTransactionEvent, buttonRequest,
	)
	if got != `{"idTokenInfo":{"status":"Accepted"}}` || err == nil {
		t.Errorf("got %s, %v, want Accepted and the fault", got, err)
	}
}

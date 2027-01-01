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

// brokenData is a CSMS that answers a TransactionEventRequest with a cost, and
// with customData that is not JSON where put puts it.
type brokenData struct {
	csms

	put func(*transactionevent.ResponseFields, *types.CustomDataType) error
}

func (b brokenData) TransactionEvent(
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

	cost, err := types.NewDecimal("1.5")
	if err != nil {
		return transactionevent.Response{}, err
	}

	fields.TotalCost = &cost

	err = b.put(&fields, &data)
	if err != nil {
		return transactionevent.Response{}, err
	}

	return transactionevent.NewResponse(fields)
}

func inAnswer(
	fields *transactionevent.ResponseFields, data *types.CustomDataType,
) error {
	fields.CustomData = data

	return nil
}

func inTokenInfo(
	fields *transactionevent.ResponseFields, data *types.CustomDataType,
) error {
	var info types.IdTokenInfoTypeFields

	info.Status = types.AuthorizationStatusEnumTypeBlocked
	info.CustomData = data

	given, err := types.NewIdTokenInfoType(info)
	fields.IdTokenInfo = &given

	return err
}

// An idToken of type NoAuthorization is accepted whatever the Decider answers
// (C02.FR.02). The fault of the Decider still reaches the caller. The cost
// stays when the fault is only in the idTokenInfo that Accepted replaces.
func TestDispatcher_noAuthorizationWithBrokenAnswer(t *testing.T) {
	t.Parallel()

	for name, test := range map[string]struct {
		put func(*transactionevent.ResponseFields, *types.CustomDataType) error

		want string
	}{
		"answer": {
			put: inAnswer, want: `{"idTokenInfo":{"status":"Accepted"}}`,
		},
		"idTokenInfo": {
			put: inTokenInfo,
			want: `{"totalCost":1.5,` +
				`"idTokenInfo":{"status":"Accepted"}}`,
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			got, err := newFixture(brokenData{
				csms: csms{}, put: test.put,
			}).handle(t, ocpp21j.ActionTransactionEvent, buttonRequest)
			if got != test.want || err == nil {
				t.Errorf("got %s, %v, want %s and the fault",
					got, err, test.want)
			}
		})
	}
}

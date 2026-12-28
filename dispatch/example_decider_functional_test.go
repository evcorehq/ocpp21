//go:build !unit && !integration

package dispatch_test

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/evcorehq/ocpp21/decider"
	"github.com/evcorehq/ocpp21/dispatch"
	"github.com/evcorehq/ocpp21/memstore"
	"github.com/evcorehq/ocpp21j"
	"github.com/evcorehq/ocpp21messages/authorize"
)

// smallBusiness accepts one IdToken. A real CSMS implements every method of the
// Decider.
type smallBusiness struct {
	decider.Decider
}

func (smallBusiness) Authorize(
	_ context.Context,
	_ ocpp21j.ChargingStationIdentity,
	request authorize.Request,
) (authorize.Response, error) {
	answer := `{"idTokenInfo":{"status":"Unknown"}}`
	if request.IdToken().IdToken().Value() == "AA00BB11" {
		answer = `{"idTokenInfo":{"status":"Accepted"}}`
	}

	response, err := ocpp21j.DecodeResponse[authorize.Response](
		json.RawMessage(answer),
	)
	if err != nil {
		return authorize.Response{}, fmt.Errorf("authorize: %w", err)
	}

	return response, nil
}

// The business decides who may charge, and the Dispatcher does the rest.
func ExampleNew() {
	dispatcher := dispatch.New(dispatch.Config{
		Store: memstore.New(), Decider: smallBusiness{Decider: nil},
	})

	identity, err := ocpp21j.NewChargingStationIdentity("CS001")
	if err != nil {
		fmt.Println(err)

		return
	}

	message, err := ocpp21j.Parse([]byte(
		`[2,"19223201","Authorize",` +
			`{"idToken":{"idToken":"AA00BB11","type":"ISO14443"}}]`,
	))
	if err != nil {
		fmt.Println(err)

		return
	}

	call, ok := message.(ocpp21j.Call)
	if !ok {
		return
	}

	answer, err := dispatcher.HandleCall(context.Background(), identity, call)
	if err != nil {
		fmt.Println(err)

		return
	}

	frame, err := answer.MarshalJSON()
	fmt.Println(string(frame), err)
	// Output:
	// [3,"19223201",{"idTokenInfo":{"status":"Accepted"}}] <nil>
}

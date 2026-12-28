//go:build !unit && !integration

package dispatch_test

import (
	"context"
	"errors"
	"fmt"

	"github.com/evcorehq/ocpp21/dispatch"
	"github.com/evcorehq/ocpp21/memstore"
	"github.com/evcorehq/ocpp21j"
)

// errNoCall reports a frame with another kind of message.
var errNoCall = errors.New("not a CALL")

// parseCall reads a CALL frame.
func parseCall(frame string) (ocpp21j.Call, error) {
	message, err := ocpp21j.Parse([]byte(frame))
	if err != nil {
		return ocpp21j.Call{}, fmt.Errorf("parse: %w", err)
	}

	call, ok := message.(ocpp21j.Call)
	if !ok {
		return ocpp21j.Call{}, errNoCall
	}

	return call, nil
}

// Without an answer of the CSMS, a station that boots stays in status Pending.
// The CSMS may not start a transaction then (B02.FR.05).
func ExampleDispatcher_Sending() {
	ctx := context.Background()
	dispatcher := dispatch.New(dispatch.Config{Store: memstore.New()})

	identity, err := ocpp21j.NewChargingStationIdentity("CS001")
	if err != nil {
		fmt.Println(err)

		return
	}

	boot, err := parseCall(`[2,"19223201","BootNotification",` +
		`{"reason":"PowerUp","chargingStation":` +
		`{"model":"SingleSocketCharger","vendorName":"VendorX"}}]`)
	if err != nil {
		fmt.Println(err)

		return
	}

	// The error tells that no Decider answered. The station has its answer.
	_, _ = dispatcher.HandleCall(ctx, identity, boot)

	start, err := parseCall(`[2,"19223202","RequestStartTransaction",` +
		`{"remoteStartId":1,"idToken":{"idToken":"AA00BB11",` +
		`"type":"ISO14443"}}]`)
	if err != nil {
		fmt.Println(err)

		return
	}

	err = dispatcher.Sending(ctx, identity, start)
	fmt.Println(errors.Is(err, dispatch.ErrNotAccepted))
	// Output: true
}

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

// errOffline is the error of a connection that has ended.
var errOffline = errors.New("the station is offline")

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

// The CALL could not go out, so no answer can belong to it.
func ExampleDispatcher_Discard() {
	ctx := context.Background()
	dispatcher := dispatch.New(dispatch.Config{Store: memstore.New()})
	write := func(ocpp21j.Call) error { return errOffline }

	identity, err := ocpp21j.NewChargingStationIdentity("CS001")
	if err != nil {
		fmt.Println(err)

		return
	}

	trigger, err := parseCall(`[2,"19223203","TriggerMessage",` +
		`{"requestedMessage":"Heartbeat"}]`)
	if err != nil {
		fmt.Println(err)

		return
	}

	err = dispatcher.Sending(ctx, identity, trigger)
	if err != nil {
		fmt.Println(err)

		return
	}

	err = write(trigger)
	if err != nil {
		fmt.Println(err)

		err = dispatcher.Discard(ctx, identity, trigger.MessageId().String())
	}

	fmt.Println(err)
	// Output:
	// the station is offline
	// <nil>
}

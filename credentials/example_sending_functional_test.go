//go:build !unit && !integration

package credentials_test

import (
	"context"
	"fmt"

	"github.com/evcorehq/ocpp21/credentials"
	"github.com/evcorehq/ocpp21j"
	"github.com/evcorehq/ocppsecurity"
)

// profileStore prints each change that it opens.
type profileStore struct {
	credentials.Store
}

func (profileStore) ProposeBasicAuthPassword(
	_ context.Context,
	_ ocpp21j.ChargingStationIdentity,
	messageId, slot string,
	hash ocppsecurity.KeyHash,
) error {
	fmt.Println("propose password for slot", slot, "in", messageId)
	fmt.Println("the slot keeps a password:", hash != ocppsecurity.KeyHash{})

	return nil
}

func (profileStore) ProposeSecurityProfile(
	_ context.Context,
	_ ocpp21j.ChargingStationIdentity,
	messageId, slot string,
	profile ocppsecurity.Profile,
) error {
	fmt.Println("propose profile", profile, "for slot", slot, "in", messageId)

	return nil
}

// Open a change before its CALL goes out.
func ExampleSending() {
	identity, err := ocpp21j.NewChargingStationIdentity("CS001")
	if err != nil {
		fmt.Println(err)

		return
	}

	message, err := ocpp21j.Parse([]byte(
		`[2,"19223201","SetNetworkProfile",{"configurationSlot":1,` +
			`"connectionData":{"ocppVersion":"OCPP20",` +
			`"ocppTransport":"JSON","ocppCsmsUrl":"wss://csms.example",` +
			`"messageTimeout":30,"securityProfile":2,` +
			`"ocppInterface":"Wired0"}}]`,
	))
	if err != nil {
		fmt.Println(err)

		return
	}

	call, ok := message.(ocpp21j.Call)
	if !ok {
		return
	}

	sending := credentials.Sending(profileStore{Store: nil})

	err = sending(context.Background(), identity, call)
	fmt.Println(err)
	// Output:
	// propose password for slot 1 in 19223201
	// the slot keeps a password: false
	// propose profile 2 for slot 1 in 19223201
	// <nil>
}

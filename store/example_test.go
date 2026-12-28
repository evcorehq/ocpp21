//go:build !functional && !integration

package store_test

import (
	"context"
	"errors"
	"fmt"

	"github.com/evcorehq/ocpp21/chargingstation"
	"github.com/evcorehq/ocpp21/memstore"
	"github.com/evcorehq/ocpp21/store"
	"github.com/evcorehq/ocpp21j"
)

// Load a Charging Station, or start a new one if the store does not know it.
func ExampleStore() {
	ctx := context.Background()

	var stations store.Store = memstore.New()

	identity, err := ocpp21j.NewChargingStationIdentity("CS001")
	if err != nil {
		fmt.Println(err)

		return
	}

	station, err := stations.ChargingStation(ctx, identity)
	if errors.Is(err, store.ErrNotFound) {
		fmt.Println("first contact")

		station, err = chargingstation.New(identity), nil
	}

	if err != nil {
		fmt.Println(err)

		return
	}

	err = stations.SaveChargingStation(ctx, station)
	if err != nil {
		fmt.Println(err)

		return
	}

	station, err = stations.ChargingStation(ctx, identity)
	fmt.Println(station.Identity(), err)
	// Output:
	// first contact
	// CS001 <nil>
}

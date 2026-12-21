//go:build !functional && !integration

package chargingstation_test

import (
	"errors"
	"testing"

	"github.com/evcorehq/ocpp21/chargingstation"
	"github.com/evcorehq/ocpp21j"
	types "github.com/evcorehq/ocpp21types"
)

const (
	stationIdentity = "CS001"
	stationModel    = "SingleSocketCharger"
)

func newChargingStation(t *testing.T) chargingstation.ChargingStation {
	t.Helper()

	identity, err := ocpp21j.NewChargingStationIdentity(stationIdentity)
	if err != nil {
		t.Fatalf("NewChargingStationIdentity: %v", err)
	}

	return chargingstation.New(identity)
}

func newStation(t *testing.T) types.ChargingStationType {
	t.Helper()

	model, err := types.NewString20(stationModel)
	if err != nil {
		t.Fatalf("NewString20: %v", err)
	}

	vendor, err := types.NewString50("VendorX")
	if err != nil {
		t.Fatalf("NewString50: %v", err)
	}

	return types.NewChargingStationType(types.ChargingStationTypeFields{
		SerialNumber:    nil,
		Model:           model,
		VendorName:      vendor,
		FirmwareVersion: nil,
		Modem:           nil,
		CustomData:      nil,
	})
}

func TestNew(t *testing.T) {
	t.Parallel()

	station := newChargingStation(t)

	if got := station.Identity().Value(); got != stationIdentity {
		t.Errorf("Identity() = %q, want %q", got, stationIdentity)
	}

	if got := station.RegistrationStatus(); got != "" {
		t.Errorf("RegistrationStatus() = %q, want empty", got)
	}

	if got := station.Station().Model().Value(); got != "" {
		t.Errorf("Station().Model() = %q, want empty", got)
	}
}

func TestBoot_RecordsStationAndStatus(t *testing.T) {
	t.Parallel()

	before := newChargingStation(t)

	after, err := before.Boot(
		newStation(t), types.RegistrationStatusEnumTypeAccepted,
	)
	if err != nil {
		t.Fatalf("Boot: %v", err)
	}

	got := after.RegistrationStatus()
	if got != types.RegistrationStatusEnumTypeAccepted {
		t.Errorf("RegistrationStatus() = %q, want Accepted", got)
	}

	if got := after.Station().Model().Value(); got != stationModel {
		t.Errorf("Station().Model() = %q, want %q", got, stationModel)
	}

	if got := before.RegistrationStatus(); got != "" {
		t.Errorf("Boot changed the original: status %q", got)
	}
}

func TestBoot_InvalidStatus(t *testing.T) {
	t.Parallel()

	station, err := newChargingStation(t).Boot(
		newStation(t), types.RegistrationStatusEnumType("Maybe"),
	)
	if !errors.Is(err, chargingstation.ErrInvalidRegistrationStatus) {
		t.Fatalf("Boot error = %v, want ErrInvalidRegistrationStatus", err)
	}

	if got := station.RegistrationStatus(); got != "" {
		t.Errorf("RegistrationStatus() = %q, want empty", got)
	}
}

package chargingstation

import (
	"errors"
	"fmt"

	"github.com/evcorehq/ocpp21j"
	types "github.com/evcorehq/ocpp21types"
)

// ErrInvalidRegistrationStatus is returned by [ChargingStation.Boot] when the
// registration status is not a value of RegistrationStatusEnumType.
var ErrInvalidRegistrationStatus = errors.New(
	"chargingstation: invalid registration status",
)

// ChargingStation is the Charging Station aggregate: one Charging Station, as
// the CSMS knows it. It is a value: each change returns a new
// ChargingStation.
//
// The zero value is a Charging Station with the empty identity that has
// never booted. Build one with [New].
type ChargingStation struct {
	identity     ocpp21j.ChargingStationIdentity
	station      types.ChargingStationType
	registration types.RegistrationStatusEnumType
}

// New returns a Charging Station with the given identity that has not sent a
// BootNotificationRequest yet.
func New(identity ocpp21j.ChargingStationIdentity) ChargingStation {
	return ChargingStation{
		identity:     identity,
		station:      types.ChargingStationType{},
		registration: "",
	}
}

// Identity returns the Charging Station identity (Part 4, section 3.1.1).
func (c ChargingStation) Identity() ocpp21j.ChargingStationIdentity {
	return c.identity
}

// Station returns the ChargingStationType of the last BootNotificationRequest,
// whatever status the CSMS answered: the CSMS learns the model of a
// Charging Station it rejects, too. Before the first boot it is the zero
// value.
func (c ChargingStation) Station() types.ChargingStationType {
	return c.station
}

// RegistrationStatus returns the registration status that the CSMS answered
// to the last BootNotificationRequest. It is empty before the first boot.
func (c ChargingStation) RegistrationStatus() types.RegistrationStatusEnumType {
	return c.registration
}

// Boot returns the Charging Station after a BootNotificationRequest and the
// registration status that the CSMS answered (use cases B01 to B03). The
// status comes from the Decider of the CSMS, or from the spec fallback; the
// aggregate does not choose it. On an error, Boot returns c unchanged.
func (c ChargingStation) Boot(
	station types.ChargingStationType,
	status types.RegistrationStatusEnumType,
) (ChargingStation, error) {
	if !status.IsValid() {
		return c, fmt.Errorf(
			"%w: %q", ErrInvalidRegistrationStatus, string(status),
		)
	}

	c.station = station
	c.registration = status

	return c, nil
}

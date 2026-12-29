package dispatch

import (
	"fmt"

	"github.com/evcorehq/ocpp21j"
	"github.com/evcorehq/ocpp21messages/clearchargingprofile"
	types "github.com/evcorehq/ocpp21types"
)

// checkClearChargingProfile returns [ErrInvalidCall] for a
// ClearChargingProfileRequest that does not say which profiles to clear
// (K10.FR.02), or that names a purpose that the CSMS must not clear
// (K10.FR.06).
func checkClearChargingProfile(call ocpp21j.Call) error {
	if call.Action() != ocpp21j.ActionClearChargingProfile {
		return nil
	}

	request, err := ocpp21j.DecodeRequest[clearchargingprofile.Request](
		call.Payload(),
	)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrInvalidCall, err)
	}

	hasID := request.ChargingProfileId() != nil
	criteria := request.ChargingProfileCriteria()

	if hasID == (criteria != nil) || (!hasID && isEmpty(*criteria)) {
		return fmt.Errorf("%w: must have either chargingProfileId, or "+
			"chargingProfileCriteria with evseId, chargingProfilePurpose or "+
			"stackLevel (K10.FR.02)", ErrInvalidCall)
	}

	if criteria != nil && isStationOnly(criteria.ChargingProfilePurpose()) {
		return fmt.Errorf("%w: chargingProfilePurpose: must not be "+
			"ChargingStationExternalConstraints or LocalGeneration "+
			"(K10.FR.06)", ErrInvalidCall)
	}

	return nil
}

// isEmpty reports whether the criteria have none of the fields that K10.FR.02
// names.
func isEmpty(criteria types.ClearChargingProfileType) bool {
	return criteria.EvseId() == nil &&
		criteria.ChargingProfilePurpose() == nil &&
		criteria.StackLevel() == nil
}

// isStationOnly reports whether the CSMS must not clear the profiles with the
// purpose.
func isStationOnly(purpose *types.ChargingProfilePurposeEnumType) bool {
	return purpose != nil && (*purpose == types.
		ChargingProfilePurposeEnumTypeChargingStationExternalConstraints ||
		*purpose == types.ChargingProfilePurposeEnumTypeLocalGeneration)
}

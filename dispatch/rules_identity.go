package dispatch

import (
	"slices"
	"strings"

	"github.com/evcorehq/ocpp21j"
	"github.com/evcorehq/ocpp21messages/setvariables"
	types "github.com/evcorehq/ocpp21types"
)

// setsForbiddenIdentity reports whether the request sets an identity that no
// Charging Station can connect with.
func setsForbiddenIdentity(request setvariables.Request) bool {
	return slices.ContainsFunc(request.SetVariableData(),
		func(data types.SetVariableDataType) bool {
			return setsIdentity(data) &&
				!isIdentity(data.AttributeValue().Value())
		})
}

// setsIdentity reports whether an entry sets the identity that the Charging
// Station connects with: the one of SecurityCtrlr, or of a network profile in
// NetworkConfiguration. Other components have an Identity of another kind.
func setsIdentity(data types.SetVariableDataType) bool {
	component := data.Component().Name().Value()

	return (strings.EqualFold(component, "SecurityCtrlr") ||
		strings.EqualFold(component, "NetworkConfiguration")) &&
		strings.EqualFold(data.Variable().Name().Value(), "Identity")
}

// isIdentity reports whether text can be the identity of a Charging Station
// (Part 4, section 3.1.1).
func isIdentity(text string) bool {
	_, err := ocpp21j.NewChargingStationIdentity(text)

	return err == nil
}

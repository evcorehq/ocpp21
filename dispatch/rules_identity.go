package dispatch

import (
	"slices"
	"strings"

	"github.com/evcorehq/ocpp21j"
	"github.com/evcorehq/ocpp21messages/setvariables"
	types "github.com/evcorehq/ocpp21types"
)

// setsForbiddenIdentity reports whether the request sets an identity that no
// Charging Station can connect with: in SecurityCtrlr, or for a network profile
// in NetworkConfiguration. Other components have an Identity of another kind.
//
// An empty one is no identity. Only a network profile can have none of its own:
// the Charging Station then uses the one of SecurityCtrlr (B09.FR.16).
func setsForbiddenIdentity(request setvariables.Request) bool {
	return slices.ContainsFunc(request.SetVariableData(),
		func(data types.SetVariableDataType) bool {
			value := data.AttributeValue().Value()

			return setsVariable(data, "SecurityCtrlr", "Identity") &&
				(value == "" || !isIdentity(value)) ||
				setsVariable(data, "NetworkConfiguration", "Identity") &&
					!isIdentity(value)
		})
}

// setsVariable reports whether an entry sets the variable of the component.
// Names are case insensitive.
func setsVariable(
	data types.SetVariableDataType,
	component, variable string,
) bool {
	return strings.EqualFold(data.Component().Name().Value(), component) &&
		strings.EqualFold(data.Variable().Name().Value(), variable)
}

// isIdentity reports whether text has the characters and the length of the
// identity of a Charging Station (Part 4, section 3.1.1).
func isIdentity(text string) bool {
	_, err := ocpp21j.NewChargingStationIdentity(text)

	return err == nil
}

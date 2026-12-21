//go:build !functional && !integration

package devicemodel_test

import (
	"fmt"

	"github.com/evcorehq/ocpp21/devicemodel"
	"github.com/evcorehq/ocpp21j"
	types "github.com/evcorehq/ocpp21types"
)

// The CSMS records the heartbeat interval that a NotifyReportRequest
// reports (use case B07), then reads it back.
func ExampleModel_Report() {
	station, err := ocpp21j.NewChargingStationIdentity("CS001")
	if err != nil {
		fmt.Println(err)

		return
	}

	name, err := types.NewIdentifierString50("OCPPCommCtrlr")
	if err != nil {
		fmt.Println(err)

		return
	}

	ctrlr, err := types.NewComponentType(types.ComponentTypeFields{
		Name:       name,
		Instance:   nil,
		Evse:       nil,
		CustomData: nil,
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	name, err = types.NewIdentifierString50("HeartbeatInterval")
	if err != nil {
		fmt.Println(err)

		return
	}

	interval := types.NewVariableType(types.VariableTypeFields{
		Name:       name,
		Instance:   nil,
		CustomData: nil,
	})

	text, err := types.NewString2500("300")
	if err != nil {
		fmt.Println(err)

		return
	}

	actual, err := types.NewVariableAttributeType(
		types.VariableAttributeTypeFields{
			Type:       nil,
			Value:      &text,
			Mutability: nil,
			Persistent: nil,
			Constant:   nil,
			CustomData: nil,
		},
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	model := devicemodel.New(station).Report(ctrlr, interval, actual)

	attributes, found := model.Attributes(ctrlr, interval)
	for _, each := range attributes {
		fmt.Println(found, each.Value())
	}
	// Output: true 300
}

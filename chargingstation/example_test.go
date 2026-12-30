//go:build !functional && !integration

package chargingstation_test

import (
	"encoding/json"
	"fmt"

	"github.com/evcorehq/ocpp21/chargingstation"
	"github.com/evcorehq/ocpp21j"
	"github.com/evcorehq/ocpp21messages/bootnotification"
	types "github.com/evcorehq/ocpp21types"
)

// A Charging Station boots, and the CSMS answers Pending. The CSMS takes a
// NotifyReportRequest only after it asked for the report.
func ExampleChargingStation() {
	identity, err := ocpp21j.NewChargingStationIdentity("CS001")
	if err != nil {
		fmt.Println(err)

		return
	}

	request, err := ocpp21j.DecodeRequest[bootnotification.Request](
		json.RawMessage(`{"reason":"PowerUp","chargingStation":
			{"model":"SingleSocketCharger","vendorName":"VendorX"}}`),
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	station, err := chargingstation.New(identity).Boot(
		request, types.RegistrationStatusEnumTypePending,
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	report := chargingstation.Message{
		Action: ocpp21j.ActionNotifyReport, RequestId: new(int32(1)),
	}

	fmt.Println(station.MaySend(report))

	// The CSMS sends a GetBaseReportRequest, and the station accepts it.
	station = station.Trigger(chargingstation.Instruction{
		MessageId: "19223201", Message: report,
	})
	station, _ = station.Accept("19223201")
	fmt.Println(station.MaySend(report))

	fmt.Println(station.MayReceive(ocpp21j.ActionRequestStartTransaction))
	// Output:
	// false
	// true
	// false
}

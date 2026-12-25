//go:build !functional && !integration

package devicemodel_test

import (
	"encoding/json"
	"fmt"

	"github.com/evcorehq/ocpp21/devicemodel"
	"github.com/evcorehq/ocpp21j"
	"github.com/evcorehq/ocpp21messages/notifyreport"
)

// A Charging Station reports a Variable, and the model lists it.
func ExampleModel() {
	request, err := ocpp21j.DecodeRequest[notifyreport.Request](
		json.RawMessage(`{"requestId":1,"seqNo":0,
			"generatedAt":"2026-12-25T10:00:00Z","reportData":[{
			"component":{"name":"OCPPCommCtrlr"},
			"variable":{"name":"HeartbeatInterval"},
			"variableAttribute":[{"value":"300"}]}]}`),
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	var model devicemodel.Model

	model = model.Report(request.ReportData()...)

	const limit = 10

	for _, report := range model.Variables("", limit) {
		for _, attribute := range report.VariableAttribute() {
			fmt.Println(devicemodel.KeyOf(report), attribute.Value())
		}
	}
	// Output: ocppcommctrlr////heartbeatinterval/ 300
}

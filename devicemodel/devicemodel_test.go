//go:build !functional && !integration

package devicemodel_test

import (
	"encoding/json"
	"slices"
	"testing"

	"github.com/evcorehq/ocpp21/devicemodel"
	"github.com/evcorehq/ocpp21j"
	"github.com/evcorehq/ocpp21messages/notifyreport"
	types "github.com/evcorehq/ocpp21types"
)

// all is a limit above the number of variables of the tests.
const (
	all = 100
	one = 1
	// first is the index of the only item of a list.
	first = 0
)

// newest is the value that a Variable was reported with last.
const newest = "2"

// report returns the report about the variable of the component.
func report(
	t *testing.T,
	component, variable, value string,
) types.ReportDataType {
	t.Helper()

	request, err := ocpp21j.DecodeRequest[notifyreport.Request](
		json.RawMessage(`{"requestId":1,"seqNo":0,
			"generatedAt":"2026-12-25T10:00:00Z","reportData":[{
			"component":` + component + `,"variable":` + variable + `,
			"variableAttribute":[{"value":"` + value + `"}]}]}`),
	)
	if err != nil {
		t.Fatal(err)
	}

	return request.ReportData()[first]
}

func TestKeyOf(t *testing.T) {
	t.Parallel()

	for want, given := range map[devicemodel.Key]types.ReportDataType{
		"securityctrlr////identity/": report(t,
			`{"name":"SecurityCtrlr"}`, `{"name":"Identity"}`, ""),
		"connector//1/2/availabilitystate/": report(t,
			`{"name":"Connector","evse":{"id":1,"connectorId":2}}`,
			`{"name":"AvailabilityState"}`, ""),
		"evse/a|b/1//power/main": report(t,
			`{"name":"EVSE","instance":"A|B","evse":{"id":1}}`,
			`{"name":"Power","instance":"Main"}`, ""),
	} {
		if got := devicemodel.KeyOf(given); got != want {
			t.Errorf("KeyOf() = %q, want %q", got, want)
		}
	}
}

func values(reports []types.ReportDataType) []string {
	found := make([]string, len(reports))
	for index, given := range reports {
		found[index] = given.VariableAttribute()[first].Value().Value()
	}

	return found
}

func TestModel_Report(t *testing.T) {
	t.Parallel()

	const component = `{"name":"SecurityCtrlr"}`

	var empty devicemodel.Model

	model := empty.Report(
		report(t, component, `{"name":"SecurityProfile"}`, "1"),
		report(t, component, `{"name":"Identity"}`, "CS001"),
	).Report(report(t, component, `{"name":"SECURITYPROFILE"}`, newest))

	reported := model.Variables("", all)
	if got := values(reported); !slices.Equal(got, []string{"CS001", newest}) {
		t.Errorf("Variables() has %v", got)
	}

	after := model.Variables(devicemodel.KeyOf(reported[first]), all)
	if got := values(after); !slices.Equal(got, []string{newest}) {
		t.Errorf("Variables() after the first has %v", got)
	}

	if got := model.Variables("", one); len(got) != one {
		t.Errorf("Variables() has %d, want the limit", len(got))
	}

	if got := empty.Variables("", all); got != nil {
		t.Errorf("the empty model has %v", got)
	}
}

// described returns a report with the characteristics dataType, and without
// any for "".
func described(t *testing.T, attribute, dataType string) types.ReportDataType {
	t.Helper()

	characteristics := ""
	if dataType != "" {
		characteristics = `,"variableCharacteristics":{"dataType":"` +
			dataType + `","supportsMonitoring":true}`
	}

	request, err := ocpp21j.DecodeRequest[notifyreport.Request](
		json.RawMessage(`{"requestId":1,"seqNo":0,
			"generatedAt":"2026-12-25T10:00:00Z","reportData":[{
			"component":{"name":"EVSE"},"variable":{"name":"Power"},
			"variableAttribute":[{"type":"` + attribute + `",
			"value":"1"}]` + characteristics + `}]}`),
	)
	if err != nil {
		t.Fatal(err)
	}

	return request.ReportData()[first]
}

// The characteristics are "Fixed read-only parameters of a variable", and a
// SummaryInventory may leave them out (B07.FR.09). The model keeps them then.
// An attribute that a later report leaves out is gone.
func TestModel_ReportKeepsCharacteristics(t *testing.T) {
	t.Parallel()

	const (
		decimal, integer = "decimal", "integer"
		actual, target   = "Actual", "Target"
	)

	for next, want := range map[string]string{
		"": decimal, integer: integer,
	} {
		var empty devicemodel.Model

		got := empty.Report(described(t, actual, decimal)).
			Report(described(t, target, next)).Variables("", all)[first]

		characteristics := got.VariableCharacteristics()
		if characteristics == nil ||
			characteristics.DataType().String() != want {
			t.Errorf("after %q: characteristics %v, want %s",
				next, characteristics, want)
		}

		attributes := got.VariableAttribute()
		if len(attributes) != one ||
			attributes[first].Type().String() != target {
			t.Errorf("after %q: attributes %v, want %s alone",
				next, attributes, target)
		}
	}
}

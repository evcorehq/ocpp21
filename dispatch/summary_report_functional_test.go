//go:build !unit && !integration

package dispatch_test

import (
	"testing"

	"github.com/evcorehq/ocpp21/internal/testutil"
	"github.com/evcorehq/ocpp21j"
)

// A FullInventory has the VariableCharacteristics (B07.FR.08), "Fixed read-only
// parameters of a variable". A SummaryInventory need not have them (B07.FR.09),
// so it must not take them away from the device model.
func TestDispatcher_summaryKeepsCharacteristics(t *testing.T) {
	t.Parallel()

	const (
		report = ocpp21j.ActionNotifyReport
		start  = `{"seqNo":0,"generatedAt":"2026-12-25T10:00:00Z",` +
			`"reportData":[{"component":{"name":"EVSE","evse":{"id":1}},` +
			`"variable":{"name":"AvailabilityState"},`
		all   = 10
		first = 0
	)

	fix := newFixture(nil)
	fix.expect(t, report, start+`"variableAttribute":[{"type":"Actual",`+
		`"value":"Available"}],"variableCharacteristics":{`+
		`"dataType":"OptionList","valuesList":"Available,Occupied",`+
		`"supportsMonitoring":true}}],"requestId":1}`, empty)
	fix.expect(t, report, start+`"variableAttribute":[{"type":"Actual",`+
		`"value":"Occupied"}]}],"requestId":2}`, empty)

	variables, err := fix.store.Variables(
		t.Context(), testutil.Identity(t, stationId), "", all,
	)
	testutil.NoError(t, err)

	attribute := variables[first].VariableAttribute()[first]
	if got := attribute.Value().Value(); got != "Occupied" {
		t.Errorf("the value is %s", got)
	}

	if variables[first].VariableCharacteristics() == nil {
		t.Error("the characteristics of the FullInventory are lost")
	}
}

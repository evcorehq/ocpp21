//go:build !unit && !integration

package dispatch_test

import (
	"encoding/json"
	"errors"
	"testing"

	"github.com/evcorehq/ocpp21/dispatch"
	"github.com/evcorehq/ocpp21/internal/testutil"
	"github.com/evcorehq/ocpp21j"
)

// In the JSON schemas of OCPP 2.1 (draft 6), 1.0 is an integer. So a station
// may send it, and it is the same number as 1.

// A pending station may send the message that the CSMS asked for (B02.FR.02),
// also with such a number.
func TestDispatcher_trigger_wholeNumber(t *testing.T) {
	t.Parallel()

	const (
		action = ocpp21j.ActionStatusNotification
		status = `{"timestamp":"2026-12-25T10:00:00Z",` +
			`"connectorStatus":"Available",`
		one   = status + `"evseId":1.0,"connectorId":1e0}`
		other = status + `"evseId":2.0,"connectorId":1}`
	)

	fix := bootedStation(t, bootPending)
	fix.trigger(t, `"StatusNotification","evse":{"id":1,"connectorId":1}`)
	fix.expect(t, action, other, securityError)
	fix.expect(t, action, one, empty)
	fix.expect(t, action, one, securityError)
}

// A pending station may send the report that the CSMS asked for.
func TestDispatcher_report_wholeNumber(t *testing.T) {
	t.Parallel()

	fix := bootedStation(t, bootPending)
	fix.sending(t, ocpp21j.ActionGetBaseReport,
		`{"requestId":7,"reportBase":"FullInventory"}`)
	fix.answered(t, ocpp21j.ActionGetBaseReport, statusAccepted)
	fix.expect(t, ocpp21j.ActionNotifyReport,
		`{"requestId":7.0,"generatedAt":"2026-12-25T10:00:00Z","seqNo":0.0}`,
		empty)
}

// The answer of a station belongs to the request, also with such a number.
func TestCheckAnswer_wholeNumber(t *testing.T) {
	t.Parallel()

	const (
		variable = `"component":{"name":"EVSE","evse":{"id":1}},` +
			`"variable":{"name":"Power"}}]}`
		same = `"component":{"name":"EVSE","evse":{"id":1.0}},` +
			`"variable":{"name":"Power"}}]}`
	)

	testutil.NoError(t, dispatch.CheckAnswer(
		ocpp21j.ActionGetVariables,
		json.RawMessage(`{"getVariableData":[{`+variable),
		json.RawMessage(`{"getVariableResult":[{`+same),
	))
	testutil.NoError(t, dispatch.CheckAnswer(
		ocpp21j.ActionClearVariableMonitoring,
		json.RawMessage(`{"id":[5]}`),
		json.RawMessage(
			`{"clearMonitoringResult":[{"id":5.0,"status":"Accepted"}]}`,
		),
	))
}

// A number with a fraction, or one that is too large, is no integer, so the
// answer does not belong to the request.
func TestCheckAnswer_notInteger(t *testing.T) {
	t.Parallel()

	for _, answered := range []string{"5.5", "1e10", "-1e10", `"5"`} {
		err := dispatch.CheckAnswer(
			ocpp21j.ActionClearVariableMonitoring,
			json.RawMessage(`{"id":[5]}`),
			json.RawMessage(`{"clearMonitoringResult":[{"id":`+answered+`}]}`),
		)
		if !errors.Is(err, dispatch.ErrWrongAnswer) {
			t.Errorf("%s: got %v, want ErrWrongAnswer", answered, err)
		}
	}
}

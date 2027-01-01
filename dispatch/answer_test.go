//go:build !functional && !integration

package dispatch_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/evcorehq/ocpp21/dispatch"
	"github.com/evcorehq/ocpp21j"
)

// The elements of the requests and responses.
const (
	interval = `"component":{"name":"OCPPCommCtrlr"},` +
		`"variable":{"name":"HeartbeatInterval"}`
	otherCase = `"component":{"name":"ocppcommctrlr"},` +
		`"variable":{"name":"heartbeatinterval"}`
	offline = `"component":{"name":"OCPPCommCtrlr"},` +
		`"variable":{"name":"OfflineThreshold"}`
	onEvse = `"component":{"name":"OCPPCommCtrlr","evse":{"id":1}},` +
		`"variable":{"name":"HeartbeatInterval"}`
	onConnector = `"component":{"name":"OCPPCommCtrlr",` +
		`"evse":{"id":1,"connectorId":0}},` +
		`"variable":{"name":"HeartbeatInterval"}`
	noInstance = `"component":{"name":"OCPPCommCtrlr","instance":""},` +
		`"variable":{"name":"HeartbeatInterval"}`
	instance = `"component":{"name":"OCPPCommCtrlr","instance":"2"},` +
		`"variable":{"name":"HeartbeatInterval"}`
	target  = `"attributeType":"Target",`
	actual  = `"attributeType":"Actual",`
	nothing = ""
)

// answerTest is an answer of the station, and the rule that it breaks.
type answerTest struct {
	asked, answered []string
	rule            string
}

// list returns a payload with the elements.
func list(field string, elements []string) json.RawMessage {
	return json.RawMessage(fmt.Sprintf(
		`{%q:[{%s}]}`, field, strings.Join(elements, `},{`),
	))
}

// The rules of B05 and B06 are the same. Those of N04 have no attributeType.
func variableTests(count, variable, attribute string) map[string]answerTest {
	return map[string]answerTest{
		"same": {[]string{interval}, []string{interval}, nothing},
		"other order": {
			[]string{interval, offline}, []string{offline, interval}, nothing,
		},
		"other case": {
			[]string{interval}, []string{otherCase}, nothing,
		},
		"default attributeType": {
			[]string{interval}, []string{actual + interval}, nothing,
		},
		"one more": {
			[]string{interval}, []string{interval, interval}, count,
		},
		"one less": {
			[]string{interval, offline}, []string{interval}, count,
		},
		"one twice": {
			[]string{interval, offline},
			[]string{interval, interval},
			count,
		},
		"other variable": {
			[]string{interval}, []string{offline}, variable,
		},
		"other EVSE": {
			[]string{interval}, []string{onEvse}, variable,
		},
		"empty instance": {
			[]string{interval}, []string{noInstance}, nothing,
		},
		"other instance": {
			[]string{noInstance}, []string{instance}, variable,
		},
		"connector 0": {
			[]string{onEvse}, []string{onConnector}, variable,
		},
		"other attributeType": {
			[]string{target + interval}, []string{interval}, attribute,
		},
	}
}

func TestCheckAnswer(t *testing.T) {
	t.Parallel()

	for action, test := range map[ocpp21j.Action]struct {
		asked, answered string
		tests           map[string]answerTest
	}{
		ocpp21j.ActionSetVariables: {
			"setVariableData", "setVariableResult",
			variableTests("B05.FR.01", "B05.FR.02", "B05.FR.03"),
		},
		ocpp21j.ActionGetVariables: {
			"getVariableData", "getVariableResult",
			variableTests("B06.FR.01", "B06.FR.02", "B06.FR.03"),
		},
		ocpp21j.ActionSetVariableMonitoring: {
			"setMonitoringData", "setMonitoringResult",
			variableTests("N04.FR.01", "N04.FR.02", "N04.FR.02"),
		},
	} {
		for name, each := range test.tests {
			err := dispatch.CheckAnswer(
				action, list(test.asked, each.asked),
				list(test.answered, each.answered),
			)
			checkBroken(t, action.String()+", "+name, err, each.rule)
		}
	}
}

func TestCheckAnswer_cleared(t *testing.T) {
	t.Parallel()

	const (
		request  = `{"id":[1,2]}`
		complete = `{"clearMonitoringResult":[{"id":2,"status":"Accepted"},` +
			`{"id":1,"status":"NotFound"}]}`
		partial = `{"clearMonitoringResult":[{"id":2,"status":"Accepted"}]}`
	)

	for response, rule := range map[string]string{
		complete: nothing, partial: "N06.FR.05", `[]`: "payload",
	} {
		err := dispatch.CheckAnswer(
			ocpp21j.ActionClearVariableMonitoring,
			json.RawMessage(request), json.RawMessage(response),
		)
		checkBroken(t, response, err, rule)
	}
}

// The answer to a signed CALL is compared as the one to its normal message
// (Part 4, section 7.2).
func TestCheckAnswer_signed(t *testing.T) {
	t.Parallel()

	for action, rule := range map[ocpp21j.Action]string{
		"GetVariables-Signed":            "B06.FR.01",
		"ClearVariableMonitoring-Signed": "N06.FR.05",
	} {
		err := dispatch.CheckAnswer(
			action,
			json.RawMessage(`{"getVariableData":[{}],"id":[1]}`),
			json.RawMessage(
				`{"getVariableResult":[],"clearMonitoringResult":[]}`,
			),
		)
		checkBroken(t, action.String(), err, rule)
	}
}

// The elements of any other answer are not compared.
func TestCheckAnswer_otherAction(t *testing.T) {
	t.Parallel()

	err := dispatch.CheckAnswer(ocpp21j.ActionReset, nil, nil)
	if err != nil {
		t.Errorf("got %v", err)
	}
}

// checkBroken fails the test unless err names the rule, or is nil for no rule.
func checkBroken(t *testing.T, name string, err error, rule string) {
	t.Helper()

	switch {
	case rule == nothing:
		if err != nil {
			t.Errorf("%s: got %v", name, err)
		}
	case !errors.Is(err, dispatch.ErrWrongAnswer) ||
		!strings.Contains(err.Error(), rule):
		t.Errorf("%s: got %v, want %s", name, err, rule)
	default:
	}
}

// The station writes the response. No text makes CheckAnswer panic, and each
// error wraps ErrWrongAnswer.
func FuzzCheckAnswer(f *testing.F) {
	f.Add(string(list("setVariableResult", []string{interval})))
	f.Add(string(list("getVariableResult", []string{offline, onEvse})))
	f.Add(string(list("setMonitoringResult", []string{onConnector})))
	f.Add(`{"clearMonitoringResult":[{"id":1}]}`)
	f.Add(`{"setVariableResult":[null]}`)
	f.Add(`[]`)

	requests := map[ocpp21j.Action]json.RawMessage{
		ocpp21j.ActionSetVariables: list(
			"setVariableData", []string{interval},
		),
		ocpp21j.ActionGetVariables: list(
			"getVariableData", []string{onEvse, offline},
		),
		ocpp21j.ActionSetVariableMonitoring: list(
			"setMonitoringData", []string{interval},
		),
		ocpp21j.ActionClearVariableMonitoring: json.RawMessage(`{"id":[1]}`),
	}

	f.Fuzz(func(t *testing.T, response string) {
		for action, request := range requests {
			err := dispatch.CheckAnswer(
				action, request, json.RawMessage(response),
			)
			if err != nil && !errors.Is(err, dispatch.ErrWrongAnswer) {
				t.Errorf("%s: %v", action, err)
			}
		}
	})
}

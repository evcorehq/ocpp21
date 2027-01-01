//go:build !unit && !integration

package credentials_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"testing"

	"github.com/evcorehq/ocpp21/credentials"
	"github.com/evcorehq/ocpp21j"
	"github.com/evcorehq/ocppsecurity"
)

const (
	station   = "CS001"
	messageID = "change-1"
	password  = "DEADBEEFDEADBEEF"
	isOK      = "accept CS001 change-1"
	isRefused = "discard CS001 change-1"
	// noPassword ends the change of the password of SecurityCtrlr.
	noPassword = `discard password CS001 change-1 ""`

	dataOpen     = `{"setVariableData":[`
	resultOpen   = `{"setVariableResult":[`
	listClose    = `]}`
	empty        = `{}`
	commCtrlr    = "OCPPCommCtrlr"
	interval     = "HeartbeatInterval"
	passwordName = "BasicAuthPassword"

	profileTLS     = 2
	profileUnknown = 4

	setVariables      = ocpp21j.ActionSetVariables
	setNetworkProfile = ocpp21j.ActionSetNetworkProfile
)

var errBroken = errors.New("broken")

// journal is a Store that writes down what it is asked, in order.
type journal struct {
	failure error
	hash    ocppsecurity.KeyHash
	lines   []string
}

func (j *journal) ProposeBasicAuthPassword(
	_ context.Context,
	identity ocpp21j.ChargingStationIdentity,
	messageId, slot string,
	hash ocppsecurity.KeyHash,
) error {
	j.hash = hash

	if hash == (ocppsecurity.KeyHash{}) {
		return j.add("no password %s %s %q", identity, messageId, slot)
	}

	return j.add("password %s %s %q", identity, messageId, slot)
}

func (j *journal) ProposeSecurityProfile(
	_ context.Context,
	identity ocpp21j.ChargingStationIdentity,
	id, slot string,
	profile ocppsecurity.Profile,
) error {
	return j.add("profile %s %s %q %d", identity, id, slot, profile)
}

func (j *journal) Accept(
	_ context.Context,
	identity ocpp21j.ChargingStationIdentity,
	id string,
) error {
	return j.add("accept %s %s", identity, id)
}

func (j *journal) AcceptBasicAuthPassword(
	_ context.Context,
	identity ocpp21j.ChargingStationIdentity,
	id, slot string,
) error {
	return j.add("accept password %s %s %q", identity, id, slot)
}

func (j *journal) Discard(
	_ context.Context,
	identity ocpp21j.ChargingStationIdentity,
	id string,
) error {
	return j.add("discard %s %s", identity, id)
}

func (j *journal) DiscardBasicAuthPassword(
	_ context.Context,
	identity ocpp21j.ChargingStationIdentity,
	id, slot string,
) error {
	return j.add("discard password %s %s %q", identity, id, slot)
}

func (j *journal) DiscardSecurityProfile(
	_ context.Context,
	identity ocpp21j.ChargingStationIdentity,
	id, slot string,
) error {
	return j.add("discard profile %s %s %q", identity, id, slot)
}

func (j *journal) add(format string, args ...any) error {
	j.lines = append(j.lines, fmt.Sprintf(format, args...))

	return j.failure
}

func identity(t *testing.T) ocpp21j.ChargingStationIdentity {
	t.Helper()

	return must(ocpp21j.NewChargingStationIdentity(station))(t)
}

// must returns the value, or fails the test when there is an error.
func must[T any](value T, err error) func(*testing.T) T {
	return func(t *testing.T) T {
		t.Helper()

		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		return value
	}
}

func newCall(
	t *testing.T, action ocpp21j.Action, payload string,
) ocpp21j.Call {
	t.Helper()

	id := must(ocpp21j.NewMessageId(messageID))(t)

	return must(ocpp21j.NewCall(id, action, json.RawMessage(payload)))(t)
}

// variable returns one SetVariableData or SetVariableResult.
func variable(component, name, rest string) string {
	return fmt.Sprintf(
		`{"component":{"name":%q},"variable":{"name":%q},%s}`,
		component, name, rest,
	)
}

func setPassword(value string) string {
	return dataOpen +
		variable(commCtrlr, interval,
			`"attributeValue":"60"`) + "," +
		variable("securityctrlr", "BASICAUTHPASSWORD",
			fmt.Sprintf(`"attributeValue":%q`, value)) + listClose
}

func networkProfile(profile int) string {
	return fmt.Sprintf(networkProfileOf(""), profile)
}

func networkPassword(value string) string {
	return fmt.Sprintf(
		networkProfileOf(fmt.Sprintf(`"basicAuthPassword":%q,`, value)),
		profileTLS,
	)
}

// networkProfileOf returns the format of a SetNetworkProfileRequest, with the
// optional fields in more.
func networkProfileOf(more string) string {
	return `{"configurationSlot":1,"connectionData":{` +
		`"ocppVersion":"OCPP20","ocppTransport":"JSON",` +
		`"ocppCsmsUrl":"wss://csms.example.com","messageTimeout":30,` +
		`"securityProfile":%d,` + more + `"ocppInterface":"Wired0"}}`
}

// Each change is stored before its CALL goes out, so the new credentials work
// also when the answer is lost (use cases A01 and A05).
func TestSending(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		action  ocpp21j.Action
		payload string
		want    []string
	}{
		"password": {
			setVariables, setPassword(password),
			[]string{`password CS001 change-1 ""`},
		},
		"target of the password": {
			setVariables,
			dataOpen + variable(
				"SecurityCtrlr", passwordName,
				`"attributeType":"Target","attributeValue":"x"`,
			) + listClose,
			nil,
		},
		"another Component": {
			setVariables,
			dataOpen + variable(
				"Vendor", passwordName, `"attributeValue":"x"`,
			) + listClose,
			nil,
		},
		"profile": {
			setNetworkProfile, networkProfile(profileTLS),
			[]string{
				`no password CS001 change-1 "1"`,
				`profile CS001 change-1 "1" 2`,
			},
		},
		"profile with a password": {
			setNetworkProfile, networkPassword(password),
			[]string{
				`password CS001 change-1 "1"`, `profile CS001 change-1 "1" 2`,
			},
		},
		"another Action": {
			ocpp21j.ActionReset, `{"type":"OnIdle"}`, nil,
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			var log journal

			err := credentials.Sending(&log)(
				t.Context(), identity(t),
				newCall(t, test.action, test.payload),
			)
			if err != nil || !slices.Equal(log.lines, test.want) {
				t.Errorf("did %q, %v; want %q", log.lines, err, test.want)
			}
		})
	}
}

// The store gets a hash of the text that the station sends as its password
// (A00.FR.205 and A01.FR.08).
func TestSending_hashesThePassword(t *testing.T) {
	t.Parallel()

	var log journal

	err := credentials.Sending(&log)(
		t.Context(), identity(t),
		newCall(t, setVariables, setPassword(password)),
	)
	if err != nil {
		t.Fatalf("Sending: %v", err)
	}

	// CS001:DEADBEEFDEADBEEF
	err = log.hash.CheckBasic(
		"Basic Q1MwMDE6REVBREJFRUZERUFEQkVFRg==", station,
	)
	if err != nil {
		t.Errorf("CheckBasic: %v", err)
	}
}

// A CALL with a value that the spec does not allow is not sent, and neither is
// one that cannot be read.
func TestSending_refuses(t *testing.T) {
	t.Parallel()

	for name, test := range map[string]struct {
		action  ocpp21j.Action
		payload string
		invalid bool
	}{
		"short password": {setVariables, setPassword("short"), true},
		"short password of a profile": {
			setNetworkProfile, networkPassword("short"), true,
		},
		"unknown profile": {
			setNetworkProfile, networkProfile(profileUnknown), true,
		},
		"no variables": {setVariables, empty, false},
		"no profile":   {setNetworkProfile, empty, false},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			var log journal

			err := credentials.Sending(&log)(
				t.Context(), identity(t),
				newCall(t, test.action, test.payload),
			)
			if err == nil || log.lines != nil ||
				errors.Is(err, credentials.ErrInvalidValue) != test.invalid {
				t.Errorf("Sending: %v, did %q", err, log.lines)
			}
		})
	}
}

func TestSending_storeFails(t *testing.T) {
	t.Parallel()

	for action, payload := range map[ocpp21j.Action]string{
		setVariables:      setPassword(password),
		setNetworkProfile: networkProfile(profileTLS),
	} {
		var log journal

		log.failure = errBroken

		err := credentials.Sending(&log)(
			t.Context(), identity(t), newCall(t, action, payload),
		)
		if !errors.Is(err, errBroken) {
			t.Errorf("%s: %v, want errBroken", action, err)
		}
	}
}

// passwordResult is a SetVariablesResponse with the status of the password.
func passwordResult(status string) string {
	return resultOpen +
		variable(commCtrlr, interval,
			`"attributeStatus":"Rejected"`) + "," +
		variable("SecurityCtrlr", passwordName,
			fmt.Sprintf(`"attributeStatus":%q`, status)) + listClose
}

// A01.FR.03: on Accepted the new password replaces the old one. A01.FR.04: on
// any refusal the old one stays. RebootRequired leaves the change open.
func TestAnswered(t *testing.T) {
	t.Parallel()

	for name, test := range map[string]struct {
		action  ocpp21j.Action
		payload string
		want    []string
	}{
		"password accepted": {
			setVariables, passwordResult("Accepted"), []string{isOK},
		},
		"password rejected": {
			setVariables, passwordResult("Rejected"), []string{noPassword},
		},
		"password not supported": {
			setVariables, passwordResult("NotSupportedAttributeType"),
			[]string{noPassword},
		},
		"password after a reboot": {
			setVariables, passwordResult("RebootRequired"), nil,
		},
		"no password": {
			setVariables, resultOpen + variable(
				commCtrlr, interval,
				`"attributeStatus":"Accepted"`,
			) + listClose, nil,
		},
		"unreadable result": {setVariables, passwordResult("Perhaps"), nil},
		"profile accepted": {
			setNetworkProfile, `{"status":"Accepted"}`,
			[]string{isOK},
		},
		"profile failed": {
			setNetworkProfile, `{"status":"Failed"}`, []string{isRefused},
		},
		"unreadable status": {setNetworkProfile, empty, nil},
		"another Action": {
			ocpp21j.ActionReset, `{"status":"Accepted"}`, nil,
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			var log journal

			answer := must(ocpp21j.NewCallResult(
				must(ocpp21j.NewMessageId(messageID))(t),
				json.RawMessage(test.payload),
			))(t)

			err := credentials.Answered(&log)(
				t.Context(), identity(t), test.action, messageID, answer,
			)
			if err != nil || !slices.Equal(log.lines, test.want) {
				t.Errorf("did %q, %v; want %q", log.lines, err, test.want)
			}
		})
	}
}

// A CALLERROR refuses the change. A store that fails leaves the answer
// untaken.
func TestAnswered_callError(t *testing.T) {
	t.Parallel()

	answer := must(ocpp21j.NewCallError(
		must(ocpp21j.NewMessageId(messageID))(t),
		ocpp21j.ErrorCodeNotSupported, "", json.RawMessage(empty),
	))(t)

	for _, failure := range []error{nil, errBroken} {
		var log journal

		log.failure = failure

		err := credentials.Answered(&log)(
			t.Context(), identity(t), setVariables, messageID, answer,
		)
		if !errors.Is(err, failure) ||
			!slices.Equal(log.lines, []string{isRefused}) {
			t.Errorf("did %q, %v; want %v", log.lines, err, failure)
		}
	}
}

//go:build !unit && !integration

package credentials_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"testing"

	"github.com/evcorehq/ocpp21/credentials"
	"github.com/evcorehq/ocpp21j"
)

const (
	securityCtrlr = "SecurityCtrlr"
	attributeOf   = `"attributeValue":%q`
	statusOf      = `"attributeStatus":%q`
	next          = ","
)

// others are Variables named BasicAuthPassword that hold no password of the
// Charging Station: each has an instance or an EVSE where the password has
// none. The text of each has a place for one more field.
func others() map[string]string {
	const (
		plain    = `"variable":{"name":"BasicAuthPassword"},%s}`
		instance = `"variable":{"name":"BasicAuthPassword","instance":"x"},%s}`
		slot     = `{"component":{"name":"NetworkConfiguration","instance":"2"`
	)

	return map[string]string{
		"instance of SecurityCtrlr": `{"component":{"name":"SecurityCtrlr",` +
			`"instance":"x"},` + plain,
		"SecurityCtrlr of an EVSE": `{"component":{"name":"SecurityCtrlr",` +
			`"evse":{"id":1}},` + plain,
		"instance of the Variable": `{"component":{"name":"SecurityCtrlr"},` +
			instance,
		"slot of an EVSE":      slot + `,"evse":{"id":1}},` + plain,
		"instance in the slot": slot + `},` + instance,
	}
}

// Only a Variable without an instance, in a Component that is not of an EVSE,
// is a password: SecurityCtrlr without an instance, or NetworkConfiguration
// with the slot as its instance. Another Variable of that name changes no
// credentials, whatever the Charging Station answers.
func TestSending_otherVariable(t *testing.T) {
	t.Parallel()

	for name, text := range others() {
		var log journal

		data := fmt.Sprintf(text, fmt.Sprintf(attributeOf, password))

		err := credentials.Sending(&log)(
			t.Context(), identity(t),
			newCall(t, setVariables, dataOpen+data+listClose),
		)
		if err != nil || log.lines != nil {
			t.Errorf("%s: Sending did %q, %v", name, log.lines, err)
		}

		result := fmt.Sprintf(text, fmt.Sprintf(statusOf, accepted))
		answer := must(ocpp21j.NewCallResult(
			must(ocpp21j.NewMessageId(messageID))(t),
			json.RawMessage(resultOpen+result+listClose),
		))(t)

		err = credentials.Answered(&log)(
			t.Context(), identity(t), setVariables, messageID, answer,
		)
		if err != nil || log.lines != nil {
			t.Errorf("%s: Answered did %q, %v", name, log.lines, err)
		}
	}
}

// A01.FR.03: the status of the password counts, not the one of another
// Variable of the same name that comes before it.
func TestAnswered_afterAnotherVariable(t *testing.T) {
	t.Parallel()

	var log journal

	other := others()["instance of SecurityCtrlr"]
	data := dataOpen +
		fmt.Sprintf(other, fmt.Sprintf(attributeOf, "FEEDFEEDFEEDFEED")) +
		next + variable(
		securityCtrlr, passwordName, fmt.Sprintf(attributeOf, password),
	) + listClose

	err := credentials.Sending(&log)(
		t.Context(), identity(t), newCall(t, setVariables, data),
	)
	if err != nil {
		t.Fatalf("Sending: %v", err)
	}

	result := resultOpen +
		fmt.Sprintf(other, fmt.Sprintf(statusOf, "UnknownComponent")) +
		next + variable(
		securityCtrlr, passwordName, fmt.Sprintf(statusOf, accepted),
	) + listClose
	answer := must(ocpp21j.NewCallResult(
		must(ocpp21j.NewMessageId(messageID))(t), json.RawMessage(result),
	))(t)

	err = credentials.Answered(&log)(
		t.Context(), identity(t), setVariables, messageID, answer,
	)

	want := []string{`password CS001 change-1 ""`, isOK}
	if err != nil || !slices.Equal(log.lines, want) {
		t.Errorf("did %q, %v; want %q", log.lines, err, want)
	}

	// CS001:DEADBEEFDEADBEEF
	err = log.hash.CheckBasic(
		"Basic Q1MwMDE6REVBREJFRUZERUFEQkVFRg==", station,
	)
	if err != nil {
		t.Errorf("CheckBasic: %v", err)
	}
}

// B05.FR.13: a request has each Variable once, so it sets each password and
// each security profile once.
func TestSending_refusesTwice(t *testing.T) {
	t.Parallel()

	const field = "attributeValue"

	for name, data := range map[string]string{
		"password": variable(
			securityCtrlr, passwordName, fmt.Sprintf(attributeOf, password),
		) + next + variable(
			"securityctrlr", passwordName,
			`"attributeType":"Actual",`+fmt.Sprintf(attributeOf, password),
		),
		"password of a slot": slotVariable(passwordName, field, password) +
			next + slotVariable("BASICAUTHPASSWORD", field, password),
		"profile of a slot": slotVariable(profileName, field, "2") +
			next + slotVariable("securityprofile", field, "3"),
	} {
		var log journal

		err := credentials.Sending(&log)(
			t.Context(), identity(t),
			newCall(t, setVariables, dataOpen+data+listClose),
		)
		if !errors.Is(err, credentials.ErrInvalidValue) || log.lines != nil {
			t.Errorf("%s: Sending: %v, did %q", name, err, log.lines)
		}
	}
}

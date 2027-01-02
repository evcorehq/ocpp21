//go:build !unit && !integration

package credentials_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/evcorehq/ocpp21/credentials"
	"github.com/evcorehq/ocpp21j"
)

const (
	profileName = "SecurityProfile"

	noSlotPassword = `discard password CS001 change-1 "2"`
	noSlotProfile  = `discard profile CS001 change-1 "2"`

	accepted       = "Accepted"
	rejected       = "Rejected"
	rebootRequired = "RebootRequired"
)

// slotVariable returns one SetVariableData or SetVariableResult for the network
// profile in slot 2.
func slotVariable(name, field, value string) string {
	return fmt.Sprintf(
		`{"component":{"name":"NetworkConfiguration","instance":"2"},`+
			`"variable":{"name":%q},%q:%q}`, name, field, value,
	)
}

// setSlot returns a SetVariablesRequest with a password and a security profile
// for slot 2.
func setSlot(password, profile string) string {
	const field = "attributeValue"

	return dataOpen + strings.Join([]string{
		slotVariable(passwordName, field, password),
		slotVariable(profileName, field, profile),
		slotVariable("OcppCsmsUrl", field, "wss://csms.example.com"),
	}, ",") + listClose
}

// Use case B09, the alternative scenario with the device model: the network
// profile of a slot gets its values from SetVariables (B09.FR.14).
func TestSending_slot(t *testing.T) {
	t.Parallel()

	var log journal

	err := credentials.Sending(&log)(
		t.Context(), identity(t),
		newCall(t, setVariables, setSlot(password, "2")),
	)

	want := []string{
		`password CS001 change-1 "2"`, `profile CS001 change-1 "2" 2`,
	}
	if err != nil || !slices.Equal(log.lines, want) {
		t.Errorf("did %q, %v; want %q", log.lines, err, want)
	}
}

// The instance names the slot. Without it there is no network profile. An empty
// string is no instance (B06.FR.15), so such an item does not change the
// credentials of SecurityCtrlr.
func TestSending_withoutSlot(t *testing.T) {
	t.Parallel()

	without := variable(
		"NetworkConfiguration", passwordName, `"attributeValue":"x"`,
	)

	for name, item := range map[string]string{
		"no instance": without,
		"empty instance": strings.ReplaceAll(
			without, `"NetworkConfiguration"`,
			`"NetworkConfiguration","instance":""`,
		),
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			var log journal

			err := credentials.Sending(&log)(t.Context(), identity(t), newCall(
				t, setVariables, dataOpen+item+listClose,
			))
			if err != nil || log.lines != nil {
				t.Errorf("did %q, %v; want nothing", log.lines, err)
			}
		})
	}
}

// One invalid value stops the CALL, and then no change is open.
func TestSending_refusesSlot(t *testing.T) {
	t.Parallel()

	for name, payload := range map[string]string{
		"short password":            setSlot("short", "2"),
		"unknown profile":           setSlot(password, "4"),
		"profile that is no number": setSlot(password, "high"),
		"profile with a zero":       setSlot(password, "02"),
		"profile with a plus":       setSlot(password, "+2"),
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			var log journal

			err := credentials.Sending(&log)(
				t.Context(), identity(t), newCall(t, setVariables, payload),
			)
			if !errors.Is(err, credentials.ErrInvalidValue) ||
				log.lines != nil {
				t.Errorf("Sending: %v, did %q", err, log.lines)
			}
		})
	}
}

// B09.FR.18: the station uses the values of a slot when it connects with it. So
// an accepted value stays open until then. An accepted password ends the older
// ones of its slot, which the station no longer has. A refused value ends, and
// the other one of the same CALL does not.
func TestAnswered_slot(t *testing.T) {
	t.Parallel()

	for name, test := range map[string]struct {
		password, profile string
		want              []string
	}{
		"accepted": {
			accepted, accepted,
			[]string{`accept password CS001 change-1 "2"`},
		},
		"after a reboot": {rebootRequired, rebootRequired, nil},
		"rejected": {
			rejected, rejected, []string{noSlotPassword, noSlotProfile},
		},
		"only the password rejected": {
			"UnknownVariable", accepted, []string{noSlotPassword},
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			const field = "attributeStatus"

			var log journal

			answer := must(ocpp21j.NewCallResult(
				must(ocpp21j.NewMessageId(messageID))(t),
				json.RawMessage(resultOpen+
					slotVariable(passwordName, field, test.password)+","+
					slotVariable(profileName, field, test.profile)+listClose),
			))(t)

			err := credentials.Answered(&log)(
				t.Context(), identity(t), setVariables, messageID, answer,
			)
			if err != nil || !slices.Equal(log.lines, test.want) {
				t.Errorf("did %q, %v; want %q", log.lines, err, test.want)
			}
		})
	}
}

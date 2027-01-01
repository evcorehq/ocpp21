//go:build !unit && !integration

package dispatch_test

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/evcorehq/ocpp21/dispatch"
	"github.com/evcorehq/ocpp21/internal/testutil"
	"github.com/evcorehq/ocpp21j"
)

// triggerStatus asks for the status of one connector (F06.FR.13).
const triggerStatus = `{"requestedMessage":"StatusNotification",` +
	`"evse":{"id":1,"connectorId":1}}`

// sampleCall is a CALL of the CSMS in testdata/calls.
type sampleCall struct {
	// Name says what the CALL is.
	Name string `json:"name"`
	// Rule is the ID of the rule that the CALL breaks. It is empty for a CALL
	// that the spec allows.
	Rule string `json:"rule"`
	// Payload is the request.
	Payload json.RawMessage `json:"payload"`
}

// The Dispatcher refuses each CALL of testdata/calls that breaks a rule of the
// CSMS, and names the rule. It allows the others.
func TestDispatcher_Sending_rules(t *testing.T) {
	t.Parallel()

	files, err := filepath.Glob(filepath.Join(root, "testdata/calls/*.json"))
	testutil.NoError(t, err)

	if files == nil {
		t.Fatal("testdata/calls has no file")
	}

	for _, file := range files {
		action := ocpp21j.Action(
			strings.TrimSuffix(filepath.Base(file), ".json"),
		)

		for _, sample := range readCalls(t, file) {
			t.Run(action.String()+"/"+sample.Name, func(t *testing.T) {
				t.Parallel()
				checkRule(t, action, sample)
			})
		}
	}
}

// readCalls returns the CALLs in the file.
func readCalls(t *testing.T, file string) []sampleCall {
	t.Helper()

	text, err := os.ReadFile(file) //nolint:gosec // a file of this module
	testutil.NoError(t, err)

	var samples []sampleCall

	testutil.NoError(t, json.Unmarshal(text, &samples))

	return samples
}

// checkRule checks that the Dispatcher refuses the CALL for its rule.
func checkRule(t *testing.T, action ocpp21j.Action, sample sampleCall) {
	t.Helper()

	err := newFixture(nil).dispatcher.Sending(t.Context(),
		testutil.Identity(t, stationId),
		newCall(t, action, string(sample.Payload)))

	if sample.Rule == "" {
		testutil.NoError(t, err)

		return
	}

	if !errors.Is(err, dispatch.ErrInvalidCall) ||
		!strings.Contains(err.Error(), "("+sample.Rule) {
		t.Errorf("got %v, want a refusal for %s", err, sample.Rule)
	}
}

// The Dispatcher refuses a request with a missing field, and a message that
// only a Charging Station sends.
func TestDispatcher_Sending_notOfTheCSMS(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		want    error
		action  ocpp21j.Action
		payload string
	}{
		"complete": {
			want: nil, action: ocpp21j.ActionReset,
			payload: `{"type":"Immediate"}`,
		},
		"missing field": {
			want: dispatch.ErrInvalidCall, action: ocpp21j.ActionReset,
			payload: `{}`,
		},
		"message of the station": {
			want:   dispatch.ErrInvalidCall,
			action: ocpp21j.ActionHeartbeat, payload: `{}`,
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			err := newFixture(nil).dispatcher.Sending(t.Context(),
				testutil.Identity(t, stationId),
				newCall(t, test.action, test.payload))
			if !errors.Is(err, test.want) {
				t.Errorf("got %v, want %v", err, test.want)
			}
		})
	}
}

// The CSMS writes the certificate. No text makes Sending panic, each error
// wraps ErrInvalidCall, and no private key passes.
func FuzzDispatcher_Sending_certificate(f *testing.F) {
	const (
		certificate = "-----BEGIN CERTIFICATE-----\nMAA=\n" +
			"-----END CERTIFICATE-----\n"
		brokenKey = "-----BEGIN PRIVATE KEY-----\n?\n" +
			"-----END PRIVATE KEY-----\n"
	)

	f.Add(certificate)
	f.Add(certificate + certificate)
	f.Add("subject=CN=A\n" + certificate)
	f.Add(brokenKey + certificate)
	f.Add(certificate + brokenKey)
	f.Add("  " + brokenKey + certificate)
	f.Add("3082")

	f.Fuzz(func(t *testing.T, text string) {
		payload, err := json.Marshal(map[string]string{
			"certificateChain": text,
		})
		testutil.NoError(t, err)

		err = newFixture(nil).dispatcher.Sending(t.Context(),
			testutil.Identity(t, stationId),
			newCall(t, ocpp21j.ActionCertificateSigned, string(payload)))
		if err == nil && hasKey(text) {
			t.Errorf("a private key passes: %q", text)
		}

		if err != nil && !errors.Is(err, dispatch.ErrInvalidCall) {
			t.Errorf("got %v, want ErrInvalidCall", err)
		}
	})
}

// hasKey reports whether a line of text begins a private key in PEM format.
func hasKey(text string) bool {
	for line := range strings.Lines(text) {
		if strings.HasPrefix(
			strings.TrimSpace(line), "-----BEGIN PRIVATE KEY",
		) {
			return true
		}
	}

	return false
}

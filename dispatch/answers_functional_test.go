//go:build !unit && !integration

package dispatch_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/evcorehq/ocpp21/internal/testutil"
	"github.com/evcorehq/ocpp21j"
)

// decided is an answer of the Decider, with the rule of the spec that it
// breaks and the reply that the Charging Station gets. Rule is empty when the
// answer keeps every rule. Reply is null for CALLERROR InternalError.
type decided struct {
	Name    string          `json:"name"`
	Rule    string          `json:"rule"`
	Request json.RawMessage `json:"request"`
	Answer  json.RawMessage `json:"answer"`
	Reply   json.RawMessage `json:"reply"`
}

// An answer of the Decider that breaks a rule of the spec counts as no answer,
// and the caller gets the reason.
func TestDispatcher_answerRules(t *testing.T) {
	t.Parallel()

	for _, action := range []ocpp21j.Action{
		ocpp21j.ActionAuthorize,
		ocpp21j.ActionGet15118EVCertificate,
		ocpp21j.ActionGetCertificateChainStatus,
		ocpp21j.ActionGetCertificateStatus,
		ocpp21j.ActionNotifyEVChargingNeeds,
		ocpp21j.ActionNotifySettlement,
		ocpp21j.ActionPullDynamicScheduleUpdate,
		ocpp21j.ActionTransactionEvent,
		ocpp21j.ActionVatNumberValidation,
	} {
		for _, test := range answersOf(t, action) {
			t.Run(action.String()+"/"+test.Name, func(t *testing.T) {
				t.Parallel()
				test.check(t, action)
			})
		}
	}
}

func answersOf(t *testing.T, action ocpp21j.Action) []decided {
	t.Helper()

	text, err := os.ReadFile(filepath.Join(
		root, "testdata", "answers", action.String()+".json",
	))
	testutil.NoError(t, err)

	var tests []decided

	testutil.NoError(t, json.Unmarshal(text, &tests))

	return tests
}

func (d decided) check(t *testing.T, action ocpp21j.Action) {
	t.Helper()

	got, err := newFixture(csms{action: string(d.Answer)}).handle(
		t, action, string(d.Request),
	)

	if (err != nil) != (d.Rule != "") ||
		err != nil && !strings.Contains(err.Error(), d.Rule) {
		t.Errorf("got the fault %v, want the rule %q", err, d.Rule)
	}

	if d.Reply == nil || string(d.Reply) == "null" {
		if got != "InternalError" {
			t.Errorf("got %s, want InternalError", got)
		}

		return
	}

	testutil.CheckJSON(t, json.RawMessage(got), d.Reply)
}

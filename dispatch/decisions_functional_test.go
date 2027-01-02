//go:build !unit && !integration

package dispatch_test

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/evcorehq/ocpp21/decider"
	"github.com/evcorehq/ocpp21/dispatch"
	"github.com/evcorehq/ocpp21/internal/testutil"
	"github.com/evcorehq/ocpp21/memstore"
	"github.com/evcorehq/ocpp21j"
	"github.com/evcorehq/ocpp21messages/authorize"
)

// The parts of a NotifyEVChargingNeedsRequest around the fields of its
// chargingNeeds.
const (
	needsBefore = `{"evseId":1,"chargingNeeds":{` +
		`"requestedEnergyTransfer":"DC"`
	needsAfter = `}}`
	streamData = `{"id":1,"pending":0,` +
		`"basetime":"2026-12-25T10:00:00Z","data":[{"t":0,"v":"230.1"}]}`
	streamAction = ocpp21j.ActionNotifyPeriodicEventStream
)

// noEvents is the count of saved events of a message that gives none.
const noEvents = 0

// noContract is the reply to Get15118EVCertificate without an answer of the
// CSMS.
const noContract = `{"status":"Failed","exiResponse":""}`

// chainStatus returns the reply to the smallest
// GetCertificateChainStatusRequest, which asks for one certificate.
func chainStatus(status, nextUpdate string) string {
	return `{"certificateStatus":[{"source":"CRL","status":"` + status +
		`","nextUpdate":"` + nextUpdate + `","certificateHashData":{` +
		`"hashAlgorithm":"SHA256","issuerNameHash":"id1",` +
		`"issuerKeyHash":"s","serialNumber":"id1"}}]}`
}

// decisions returns the messages whose answer comes from the CSMS as it is,
// and the reply when the CSMS gives none: the answer of the spec, or empty for
// CALLERROR InternalError.
func decisions() map[ocpp21j.Action]string {
	return map[ocpp21j.Action]string{
		ocpp21j.ActionGet15118EVCertificate: noContract,
		ocpp21j.ActionGetCertificateChainStatus: chainStatus(
			"Failed", "2026-12-25T10:00:01Z",
		),
		ocpp21j.ActionGetCertificateStatus:      `{"status":"Failed"}`,
		ocpp21j.ActionNotifyEVChargingSchedule:  "",
		ocpp21j.ActionNotifySettlement:          empty,
		ocpp21j.ActionOpenPeriodicEventStream:   statusRejected,
		ocpp21j.ActionPullDynamicScheduleUpdate: statusRejected,
		ocpp21j.ActionVatNumberValidation:       "",
	}
}

func TestDispatcher_decisions(t *testing.T) {
	t.Parallel()

	for action, fallback := range decisions() {
		t.Run(action.String(), func(t *testing.T) {
			t.Parallel()

			request := string(testutil.Payload(
				t, root, action.String()+"Request",
			).Minimal)

			newFixture(accepting()).expect(
				t, action, request, accepting()[action],
			)

			for _, silent := range []decider.Decider{nil, csms{}} {
				expectFallback(t, silent, action, request, fallback)
			}
		})
	}
}

// expectFallback fails the test unless the reply is the fallback.
func expectFallback(
	t *testing.T,
	csms decider.Decider,
	action ocpp21j.Action,
	request, fallback string,
) {
	t.Helper()

	fix := newFixture(csms)

	if fallback == "" {
		fix.expectFault(t, action, request)

		return
	}

	fix.expectFallback(t, csms, action, request, fallback)
}

// The messages that only ask the CSMS something give no event, as Authorize.
func TestDispatcher_questionsGiveNoEvent(t *testing.T) {
	t.Parallel()

	for _, action := range []ocpp21j.Action{
		ocpp21j.ActionGet15118EVCertificate,
		ocpp21j.ActionGetCertificateChainStatus,
		ocpp21j.ActionGetCertificateStatus,
		ocpp21j.ActionPullDynamicScheduleUpdate,
		ocpp21j.ActionVatNumberValidation,
	} {
		fix := newFixture(accepting())

		fix.expect(t, action, string(testutil.Payload(
			t, root, action.String()+"Request",
		).Full), accepting()[action])

		if saved := fix.store.Events(); len(saved) != noEvents {
			t.Errorf("%s: saved %v, want nothing", action, saved)
		}
	}
}

// K15.FR.04, K18.FR.04 and K19.FR.04: the status says that there is no
// charging profile, in the way of the ISO 15118 version of the EV. A value that
// only ISO 15118-20 has shows that version, also without a controlMode, which
// is optional.
func TestDispatcher_noChargingProfile(t *testing.T) {
	t.Parallel()

	const (
		noProfile = `{"status":"NoChargingProfile"}`
		dcNeeds   = `,"dcChargingParameters":` +
			`{"evMaxCurrent":200,"evMaxVoltage":400}`
		v2xNeeds = `,"v2xChargingParameters":{"maxChargePower":8000}`
		before   = `{"evseId":1,"chargingNeeds":{"requestedEnergyTransfer":"`
	)

	for name, test := range map[string]struct{ request, want string }{
		"ISO 15118-2":   {needsBefore + dcNeeds + needsAfter, statusRejected},
		"no parameters": {needsBefore + needsAfter, statusRejected},
		"control mode": {
			needsBefore + `,"controlMode":"DynamicControl"` + needsAfter,
			noProfile,
		},
		"V2X parameters": {needsBefore + v2xNeeds + needsAfter, noProfile},
		"energy transfer of ISO 15118-20": {
			before + `DC_BPT"` + v2xNeeds + needsAfter, noProfile,
		},
		"energy transfer of ISO 15118-20 with DC parameters": {
			before + `DC_ACDP"` + dcNeeds + needsAfter, noProfile,
		},
		"mobility needs mode": {
			needsBefore + `,"mobilityNeedsMode":"EVCC"` + dcNeeds + needsAfter,
			noProfile,
		},
		"available energy transfers": {
			needsBefore + `,"availableEnergyTransfer":["DC","DC_BPT"]` +
				dcNeeds + needsAfter,
			noProfile,
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			fix := newFixture(nil)
			fix.expect(
				t, ocpp21j.ActionNotifyEVChargingNeeds, test.request, test.want,
			)
		})
	}

	accepts := newFixture(accepting())
	accepts.expect(t, ocpp21j.ActionNotifyEVChargingNeeds,
		needsBefore+needsAfter, statusAccepted)
}

func newSend(
	t *testing.T, action ocpp21j.Action, payload string,
) ocpp21j.Send {
	t.Helper()

	messageId, err := ocpp21j.NewMessageId("m1")
	testutil.NoError(t, err)

	message, err := ocpp21j.NewSend(
		messageId, action, json.RawMessage(payload),
	)
	testutil.NoError(t, err)

	return message
}

// Use case N11: the data of a stream is an event without an answer.
func TestDispatcher_HandleSend(t *testing.T) {
	t.Parallel()

	fix := newFixture(accepting())

	testutil.NoError(t, fix.dispatcher.HandleSend(
		t.Context(), testutil.Identity(t, stationId),
		newSend(t, streamAction, streamData),
	))

	event := fix.onlyEvent(t)
	if event.Action != streamAction || event.Response != nil {
		t.Errorf("saved %v", event)
	}

	testutil.CheckJSON(t, event.Request, json.RawMessage(streamData))
}

func TestDispatcher_HandleSendRefuses(t *testing.T) {
	t.Parallel()

	fix := newFixture(accepting())

	err := fix.dispatcher.HandleSend(
		t.Context(), testutil.Identity(t, stationId),
		newSend(t, ocpp21j.ActionHeartbeat, empty),
	)
	if !errors.Is(err, dispatch.ErrSendRefused) {
		t.Errorf("Heartbeat: %v, want ErrSendRefused", err)
	}

	err = fix.dispatcher.HandleSend(
		t.Context(), testutil.Identity(t, stationId),
		newSend(t, streamAction, empty),
	)

	_, ok := errors.AsType[*ocpp21j.PayloadError](err)
	if !ok {
		t.Errorf("no fields: %v, want a PayloadError", err)
	}

	if saved := fix.store.Events(); len(saved) != noEvents {
		t.Errorf("saved %v, want nothing", saved)
	}
}

// B02.FR.09: a station that is Pending sends nothing the CSMS did not ask for.
func TestDispatcher_HandleSendPending(t *testing.T) {
	t.Parallel()

	fix := newFixture(csms{ocpp21j.ActionBootNotification: booted(bootPending)})

	_, err := fix.handle(t, ocpp21j.ActionBootNotification, bootRequest)
	testutil.NoError(t, err)

	err = fix.dispatcher.HandleSend(
		t.Context(), testutil.Identity(t, stationId),
		newSend(t, streamAction, streamData),
	)
	if !errors.Is(err, dispatch.ErrSendRefused) {
		t.Errorf("got %v, want ErrSendRefused", err)
	}
}

func TestDispatcher_HandleSendStoreFails(t *testing.T) {
	t.Parallel()

	for _, store := range []brokenStore{
		{Store: memstore.New(), loadErr: errBroken},
		{Store: memstore.New(), loadErr: nil},
	} {
		err := dispatch.New(dispatch.Config{
			Store: store, Decider: nil, Now: nil, ReceivedAt: time.Time{},
		}).HandleSend(
			t.Context(), testutil.Identity(t, stationId),
			newSend(t, streamAction, streamData),
		)
		if !errors.Is(err, errBroken) {
			t.Errorf("got %v, want the fault of the store", err)
		}
	}
}

// forwarding is a CSMS that accepts everything, but gives the fault of another
// CALL with its answer to Authorize.
type forwarding struct {
	csms

	fault error
}

func (f forwarding) Authorize(
	ctx context.Context,
	identity ocpp21j.ChargingStationIdentity,
	request authorize.Request,
) (authorize.Response, error) {
	response, err := f.csms.Authorize(ctx, identity, request)

	return response, errors.Join(err, f.fault)
}

// The fault next to the fallback of one CALL does not make the answer of
// another CALL a fallback.
func TestDispatcher_faultOfAnotherCall(t *testing.T) {
	t.Parallel()

	_, fault := newFixture(csms{}).handle(
		t, ocpp21j.ActionSignCertificate, signRequest,
	)
	if fault == nil {
		t.Fatal("no fault")
	}

	newFixture(forwarding{csms: accepting(), fault: fault}).expectFault(
		t, ocpp21j.ActionAuthorize, authorizeRequest,
	)
}

//go:build !unit && !integration

package dispatch_test

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/evcorehq/ocpp21/chargingstation"
	"github.com/evcorehq/ocpp21/dispatch"
	"github.com/evcorehq/ocpp21/events"
	"github.com/evcorehq/ocpp21/internal/testutil"
	"github.com/evcorehq/ocpp21/memstore"
	"github.com/evcorehq/ocpp21j"
)

var errNoDatabase = errors.New("no database")

// The payloads of the messages that the CSMS asks for.
const (
	baseReport = `{"requestId":1,"reportBase":"FullInventory"}`
	reportPart = `{"requestId":1,"seqNo":0,"tbc":true,` +
		`"generatedAt":"2026-12-25T10:00:00Z"}`
	reportEnd = `{"requestId":1,"seqNo":1,` +
		`"generatedAt":"2026-12-25T10:00:00Z"}`
	signTrigger = `{"requestedMessage":"SignV2GCertificate"}`
	// oneTime is how often strings.Replace replaces.
	oneTime = 1
)

// pendingStation returns a fixture whose station has the status Pending.
func pendingStation(t *testing.T) fixture {
	t.Helper()

	fix := newFixture(csms{
		ocpp21j.ActionBootNotification: booted(bootPending),
		ocpp21j.ActionSignCertificate:  statusRejected,
	})

	_, err := fix.handle(t, ocpp21j.ActionBootNotification, bootRequest)
	testutil.NoError(t, err)

	return fix
}

// sending passes a CALL of the CSMS to Sending.
func (f fixture) sending(
	t *testing.T,
	action ocpp21j.Action,
	payload string,
) {
	t.Helper()

	err := f.dispatcher.Sending(t.Context(), testutil.Identity(t, stationId),
		newCall(t, action, payload))
	if err != nil {
		t.Errorf("Sending %s: %v", action, err)
	}
}

// answered passes the answer to the CALL with the Action to Answered.
func (f fixture) answered(
	t *testing.T,
	action ocpp21j.Action,
	payload string,
) {
	t.Helper()

	answer, err := ocpp21j.NewCallResult(messageId(t), json.RawMessage(payload))
	testutil.NoError(t, err)

	testutil.NoError(t, f.dispatcher.Answered(
		t.Context(), testutil.Identity(t, stationId), action, answer,
	))
}

// B02.FR.09: in status Pending the station may send only a
// BootNotificationRequest and the messages that the CSMS triggered. It accepts
// the trigger before it sends the message (F06.FR.04 and F06.FR.05).
func TestDispatcher_Answered(t *testing.T) {
	t.Parallel()

	const (
		status  = ocpp21j.ActionStatusNotification
		trigger = ocpp21j.ActionTriggerMessage
	)

	otherConnector := strings.Replace(
		statusRequest, `"connectorId":1`, `"connectorId":2`, oneTime,
	)

	fix := pendingStation(t)
	fix.expect(t, status, statusRequest, securityError)

	fix.sending(t, trigger, triggerStatus)
	fix.expect(t, status, statusRequest, securityError)
	fix.answered(t, trigger, statusRejected)
	fix.expect(t, status, statusRequest, securityError)

	fix.sending(t, trigger, triggerStatus)
	fix.answered(t, ocpp21j.ActionReset, statusAccepted)
	fix.expect(t, status, statusRequest, securityError)
	fix.answered(t, trigger, statusAccepted)
	fix.expect(t, status, otherConnector, securityError)
	fix.expect(t, status, statusRequest, empty)
	fix.expect(t, status, statusRequest, securityError)
}

// A trigger that the station answered after the timeout still counts.
func TestDispatcher_Answered_late(t *testing.T) {
	t.Parallel()

	fix := pendingStation(t)
	fix.sending(t, ocpp21j.ActionTriggerMessage, triggerStatus)
	fix.answered(t, "", statusAccepted)
	fix.expect(t, ocpp21j.ActionStatusNotification, statusRequest, empty)
}

// A CALLERROR accepts nothing.
func TestDispatcher_Answered_callError(t *testing.T) {
	t.Parallel()

	fix := pendingStation(t)
	fix.sending(t, ocpp21j.ActionTriggerMessage, triggerStatus)

	refusal, err := ocpp21j.NewCallError(
		messageId(t), ocpp21j.ErrorCodeInternalError, "",
		json.RawMessage(empty),
	)
	testutil.NoError(t, err)
	testutil.NoError(t, fix.dispatcher.Answered(
		t.Context(), testutil.Identity(t, stationId),
		ocpp21j.ActionTriggerMessage, refusal,
	))

	fix.expect(t, ocpp21j.ActionStatusNotification, statusRequest,
		securityError)
}

// A report can have many parts. Its instruction ends with the last one.
func TestDispatcher_Answered_report(t *testing.T) {
	t.Parallel()

	for action, request := range map[ocpp21j.Action]string{
		ocpp21j.ActionGetBaseReport: baseReport,
		ocpp21j.ActionGetReport:     `{"requestId":1}`,
	} {
		fix := pendingStation(t)
		fix.sending(t, action, request)
		fix.answered(t, action, statusAccepted)

		fix.expect(t, ocpp21j.ActionNotifyReport, strings.Replace(
			reportEnd, `"requestId":1`, `"requestId":2`, oneTime,
		), securityError)
		fix.expect(t, ocpp21j.ActionNotifyReport, reportPart, empty)
		fix.expect(t, ocpp21j.ActionNotifyReport, reportEnd, empty)
		fix.expect(t, ocpp21j.ActionNotifyReport, reportEnd, securityError)
	}
}

// A custom trigger with the name of a message (F06.FR.18) asks for the same as
// the trigger for that message.
func TestDispatcher_Answered_custom(t *testing.T) {
	t.Parallel()

	const beat = ocpp21j.ActionHeartbeat

	fix := pendingStation(t)
	fix.sending(t, ocpp21j.ActionTriggerMessage,
		`{"requestedMessage":"CustomTrigger","customTrigger":"Heartbeat"}`)
	fix.answered(t, ocpp21j.ActionTriggerMessage, statusAccepted)

	got, err := fix.handle(t, beat, empty)
	testutil.NoError(t, err)

	if got == securityError {
		t.Error("the station may not send its first Heartbeat")
	}

	fix.expect(t, beat, empty, securityError)
}

// A SEND that was triggered counts once too.
func TestDispatcher_Answered_send(t *testing.T) {
	t.Parallel()

	fix := pendingStation(t)
	fix.sending(t, ocpp21j.ActionTriggerMessage,
		`{"requestedMessage":"CustomTrigger",`+
			`"customTrigger":"NotifyPeriodicEventStream"}`)
	fix.answered(t, ocpp21j.ActionTriggerMessage, statusAccepted)

	for _, want := range []error{nil, dispatch.ErrSendRefused} {
		err := fix.dispatcher.HandleSend(
			t.Context(), testutil.Identity(t, stationId),
			newSend(t, streamAction, streamData),
		)
		if !errors.Is(err, want) {
			t.Errorf("HandleSend: %v, want %v", err, want)
		}
	}

	saved := slices.DeleteFunc(fix.store.Events(), func(r events.Record) bool {
		event, ok := r.Event.(events.MessageReceived)

		return !ok || event.Action != streamAction
	})
	if len(saved) != oneTime {
		t.Errorf("%d events of the stream, want %d", len(saved), oneTime)
	}
}

// The station may repeat a SignCertificateRequest (A02.FR.17), so its
// instruction does not end with the first one.
func TestDispatcher_Answered_certificate(t *testing.T) {
	t.Parallel()

	const sign = ocpp21j.ActionSignCertificate

	fix := pendingStation(t)
	fix.sending(t, ocpp21j.ActionTriggerMessage, signTrigger)
	fix.answered(t, ocpp21j.ActionTriggerMessage, statusAccepted)

	fix.expect(t, sign, signRequest, statusRejected)
	fix.expect(t, sign, signRequest, statusRejected)
}

// A CALL with the message ID of an unanswered trigger ends it, also when the
// CALL asks for no message. Its late answer lets nothing in.
func TestDispatcher_Sending_sameMessageId(t *testing.T) {
	t.Parallel()

	fix := pendingStation(t)
	fix.sending(t, ocpp21j.ActionTriggerMessage, signTrigger)
	fix.sending(t, ocpp21j.ActionReset, `{"type":"Immediate"}`)
	fix.answered(t, "", statusAccepted)

	fix.expect(t, ocpp21j.ActionSignCertificate, signRequest, securityError)
}

// The CSMS can answer Pending after the CALL went out: at the first boot, or at
// a new one. The message is still "a message triggered by one of the following
// messages" (B02.FR.09).
func TestDispatcher_Sending_beforePending(t *testing.T) {
	t.Parallel()

	const boot = ocpp21j.ActionBootNotification

	fix := newFixture(csms{boot: booted(bootAccepted)})

	for _, status := range []string{"none", bootAccepted} {
		fix.sending(t, ocpp21j.ActionGetBaseReport, baseReport)

		pending := fix.with(csms{boot: booted(bootPending)})

		_, err := pending.handle(t, boot, bootRequest)
		testutil.NoError(t, err)

		t.Logf("status before: %s", status)
		pending.answered(t, ocpp21j.ActionGetBaseReport, statusAccepted)
		pending.expect(t, ocpp21j.ActionNotifyReport, reportPart, empty)
		pending.expect(t, ocpp21j.ActionNotifyReport, reportEnd, empty)
		pending.expect(
			t, ocpp21j.ActionNotifyReport, reportEnd, securityError,
		)

		_, err = fix.handle(t, boot, bootRequest)
		testutil.NoError(t, err)
	}
}

// with returns the fixture with another CSMS and the same store.
func (f fixture) with(decider csms) fixture {
	f.dispatcher = dispatch.New(dispatch.Config{
		Store: f.store, Decider: decider, Now: nil, ReceivedAt: time.Time{},
	})

	return f
}

// A message ends its instruction also while the station is accepted, so a later
// status Pending does not let it in again.
func TestDispatcher_Answered_whileAccepted(t *testing.T) {
	t.Parallel()

	const boot = ocpp21j.ActionBootNotification

	fix := newFixture(csms{boot: booted(bootAccepted)})

	_, err := fix.handle(t, boot, bootRequest)
	testutil.NoError(t, err)

	fix.sending(t, ocpp21j.ActionTriggerMessage, triggerStatus)
	fix.answered(t, ocpp21j.ActionTriggerMessage, statusAccepted)
	fix.expect(t, ocpp21j.ActionStatusNotification, statusRequest, empty)

	fix = fix.with(csms{boot: booted(bootPending)})

	_, err = fix.handle(t, boot, bootRequest)
	testutil.NoError(t, err)

	fix.expect(
		t, ocpp21j.ActionStatusNotification, statusRequest, securityError,
	)
}

// No answer can belong to a CALL that never went out (B02.FR.09).
func TestDispatcher_Discard(t *testing.T) {
	t.Parallel()

	fix := pendingStation(t)
	fix.sending(t, ocpp21j.ActionTriggerMessage, triggerStatus)

	discard := func(messageId string) {
		testutil.NoError(t, fix.dispatcher.Discard(
			t.Context(), testutil.Identity(t, stationId), messageId,
		))
	}

	discard("another CALL")
	fix.answered(t, "", statusAccepted)
	discard(messageId(t).String())
	fix.expect(t, ocpp21j.ActionStatusNotification, statusRequest, empty)

	fix.sending(t, ocpp21j.ActionTriggerMessage, triggerStatus)
	discard(messageId(t).String())
	fix.answered(t, "", statusAccepted)
	fix.expect(
		t, ocpp21j.ActionStatusNotification, statusRequest, securityError,
	)
}

// Sending, Answered and Discard return the fault of the store.
func TestDispatcher_storeFault(t *testing.T) {
	t.Parallel()

	const trigger = ocpp21j.ActionTriggerMessage

	identity := testutil.Identity(t, stationId)
	call := newCall(t, trigger, triggerStatus)

	answer, err := ocpp21j.NewCallResult(
		messageId(t), json.RawMessage(statusAccepted),
	)
	testutil.NoError(t, err)

	for name, run := range map[string]func(
		context.Context, *dispatch.Dispatcher,
	) error{
		"Sending": func(ctx context.Context, with *dispatch.Dispatcher) error {
			return with.Sending(ctx, identity, call)
		},
		"Answered": func(ctx context.Context, with *dispatch.Dispatcher) error {
			return with.Answered(ctx, identity, trigger, answer)
		},
		"Discard": func(ctx context.Context, with *dispatch.Dispatcher) error {
			return with.Discard(ctx, identity, "m1")
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			err := run(t.Context(), dispatch.New(dispatch.Config{
				Store: brokenStore{
					Store: memstore.New(), loadErr: errNoDatabase,
				},
				Decider: nil, Now: nil, ReceivedAt: time.Time{},
			}))
			if !errors.Is(err, errNoDatabase) {
				t.Errorf("got %v, want the fault of the store", err)
			}
		})
	}
}

// Only a valid answer accepts a trigger. One that breaks the schema does not,
// also when it looks like Accepted, and also when it came after the timeout.
func TestDispatcher_Answered_invalid(t *testing.T) {
	t.Parallel()

	const status = ocpp21j.ActionStatusNotification

	for _, action := range []ocpp21j.Action{
		ocpp21j.ActionTriggerMessage, "",
	} {
		for _, answer := range []string{
			`{"STATUS":"Accepted"}`,
			`{"status":"accepted"}`,
			`{"status":"Accepted","other":1}`,
			`{"status":"Accepted","statusInfo":{}}`,
			empty,
		} {
			fix := pendingStation(t)
			fix.sending(t, ocpp21j.ActionTriggerMessage, triggerStatus)
			fix.answered(t, action, answer)
			fix.expect(t, status, statusRequest, securityError)
		}
	}
}

// failingSave is a store whose save number fails fails. That save also calls
// stop, when it is set, and no save works after the end of its context.
type failingSave struct {
	*memstore.Store

	saves, fails int
	stop         context.CancelFunc
}

func (s *failingSave) SaveChargingStation(
	ctx context.Context,
	station chargingstation.ChargingStation,
	saved ...events.Record,
) error {
	s.saves++
	if s.saves == s.fails && s.stop != nil {
		s.stop()
	}

	if s.saves == s.fails || ctx.Err() != nil {
		return errNoDatabase
	}

	//nolint:wrapcheck // a test double
	return s.Store.SaveChargingStation(ctx, station, saved...)
}

// The station may send the message of a trigger once (B02.FR.09). After a fault
// of the store it can send the message again, and nothing is stored twice.
func TestDispatcher_HandleCall_triggerStoreFault(t *testing.T) {
	t.Parallel()

	const (
		status = ocpp21j.ActionStatusNotification
		// First the trigger ends, and then the handler saves the status.
		endOfTrigger, handled = 1, 2
	)

	for _, fails := range []int{endOfTrigger, handled} {
		saves, fix := triggeredStatus(t)
		saves.fails = saves.saves + fails
		before := saves.Events()

		fix.expectFault(t, status, statusRequest)

		if got := saves.Events(); len(got) != len(before) {
			t.Errorf("save %d fails: got events %v, want %v", fails, got,
				before)
		}

		fix.expect(t, status, statusRequest, empty)
		fix.expect(t, status, statusRequest, securityError)
	}
}

// A message that the CSMS refuses does not use up the trigger.
func TestDispatcher_HandleCall_triggerRefused(t *testing.T) {
	t.Parallel()

	const status = ocpp21j.ActionStatusNotification

	fix := pendingStation(t)
	fix.sending(t, ocpp21j.ActionTriggerMessage, triggerStatus)
	fix.answered(t, ocpp21j.ActionTriggerMessage, statusAccepted)

	wrong := strings.ReplaceAll(statusRequest, "Available", "Unknown")
	fix.expect(t, status, wrong, "PropertyConstraintViolation")
	fix.expect(t, status, statusRequest, empty)
	fix.expect(t, status, statusRequest, securityError)
}

// triggeredStatus returns the Dispatcher of a pending station that accepted a
// trigger for its status, and its store.
func triggeredStatus(t *testing.T) (*failingSave, fixture) {
	t.Helper()

	saves := new(failingSave)
	saves.Store = memstore.New()

	fix := fixture{store: saves.Store, dispatcher: dispatch.New(dispatch.Config{
		Store: saves,
		Decider: csms{
			ocpp21j.ActionBootNotification: booted(bootPending),
		},
		Now: nil, ReceivedAt: time.Time{},
	})}

	_, err := fix.handle(t, ocpp21j.ActionBootNotification, bootRequest)
	testutil.NoError(t, err)
	fix.sending(t, ocpp21j.ActionTriggerMessage, triggerStatus)
	fix.answered(t, ocpp21j.ActionTriggerMessage, statusAccepted)

	return saves, fix
}

// The time of a CALL can end while its handler runs. The trigger still opens
// again.
func TestDispatcher_HandleCall_triggerCanceled(t *testing.T) {
	t.Parallel()

	const (
		status  = ocpp21j.ActionStatusNotification
		handled = 2
	)

	saves, fix := triggeredStatus(t)
	saves.fails = saves.saves + handled

	ctx, cancel := context.WithCancel(t.Context())
	saves.stop = cancel

	answer, err := fix.dispatcher.HandleCall(
		ctx, testutil.Identity(t, stationId), newCall(t, status, statusRequest),
	)
	if !errors.Is(err, errNoDatabase) {
		t.Errorf("got %v, %v; want the fault of the store", answer, err)
	}

	fix.expect(t, status, statusRequest, empty)
	fix.expect(t, status, statusRequest, securityError)
}

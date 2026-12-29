//go:build !unit && !integration

package dispatch_test

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/evcorehq/ocpp21/chargingstation"
	"github.com/evcorehq/ocpp21/decider"
	"github.com/evcorehq/ocpp21/dispatch"
	"github.com/evcorehq/ocpp21/events"
	"github.com/evcorehq/ocpp21/internal/testutil"
	"github.com/evcorehq/ocpp21/memstore"
	"github.com/evcorehq/ocpp21j"
	"github.com/evcorehq/ocpp21messages/authorize"
	"github.com/evcorehq/ocpp21messages/bootnotification"
	"github.com/evcorehq/ocpp21messages/datatransfer"
	"github.com/evcorehq/ocpp21messages/get15118evcertificate"
	"github.com/evcorehq/ocpp21messages/getcertificatechainstatus"
	"github.com/evcorehq/ocpp21messages/getcertificatestatus"
	"github.com/evcorehq/ocpp21messages/notifyevchargingneeds"
	"github.com/evcorehq/ocpp21messages/notifyevchargingschedule"
	"github.com/evcorehq/ocpp21messages/notifysettlement"
	"github.com/evcorehq/ocpp21messages/openperiodiceventstream"
	"github.com/evcorehq/ocpp21messages/pulldynamicscheduleupdate"
	"github.com/evcorehq/ocpp21messages/signcertificate"
	"github.com/evcorehq/ocpp21messages/transactionevent"
	"github.com/evcorehq/ocpp21messages/vatnumbervalidation"
)

// The payloads of the tests.
const (
	bootRequest = `{"reason":"PowerUp","chargingStation":` +
		`{"model":"M1","vendorName":"V1"}}`
	statusRequest = `{"timestamp":"2026-12-25T10:00:00Z",` +
		`"connectorStatus":"Available","evseId":1,"connectorId":1}`
	eventRequest = `{"eventType":"Started","seqNo":0,` +
		`"timestamp":"2026-12-25T10:00:00Z","triggerReason":"CablePluggedIn",` +
		`"transactionInfo":{"transactionId":"T1"}}`
	tokenRequest = `{"eventType":"Updated","seqNo":1,` +
		`"timestamp":"2026-12-25T10:00:00Z","triggerReason":"Authorized",` +
		`"transactionInfo":{"transactionId":"T1"},` +
		`"idToken":{"idToken":"A1","type":"Central"}}`
	buttonRequest = `{"eventType":"Started","seqNo":0,` +
		`"timestamp":"2026-12-25T10:00:00Z","triggerReason":"Authorized",` +
		`"transactionInfo":{"transactionId":"T1"},` +
		`"idToken":{"idToken":"","type":"NoAuthorization"}}`
	authorizeRequest = `{"idToken":{"idToken":"A1","type":"Central"}}`
	accepted         = `{"idTokenInfo":{"status":"Accepted"}}`
	signRequest      = `{"csr":"x"}`
	transferRequest  = `{"vendorId":"v"}`
	// bootAccepted is the status that lets a station send every message.
	bootAccepted   = "Accepted"
	statusAccepted = `{"status":"Accepted"}`
	acceptedWith   = `{"status":"Accepted",`
	statusRejected = `{"status":"Rejected"}`
	securityError  = "SecurityError"
	oneEvent       = 1
	// unknownAction is an Action that OCPP 2.1 does not have.
	unknownAction = "MakeCoffee"
	// now is 2026-12-25T10:00:01Z in milliseconds.
	now       = 1798192801000
	empty     = `{}`
	stationId = "CS001"
	root      = ".."
)

var errBroken = errors.New("broken")

// csms is a Decider with the JSON of its answer to each Action.
type csms map[ocpp21j.Action]string

//nolint:ireturn // R is a type parameter, not an interface.
func answer[R ocpp21j.ResponsePayload](
	given csms,
	action ocpp21j.Action,
) (R, error) {
	text, found := given[action]
	if !found {
		var none R

		return none, errBroken
	}

	return ocpp21j.DecodeResponse[R](json.RawMessage(text))
}

func (c csms) Authorize(
	context.Context, ocpp21j.ChargingStationIdentity, authorize.Request,
) (authorize.Response, error) {
	return answer[authorize.Response](c, ocpp21j.ActionAuthorize)
}

func (c csms) BootNotification(
	context.Context, ocpp21j.ChargingStationIdentity,
	bootnotification.Request,
) (bootnotification.Response, error) {
	return answer[bootnotification.Response](c, ocpp21j.ActionBootNotification)
}

func (c csms) DataTransfer(
	context.Context, ocpp21j.ChargingStationIdentity, datatransfer.Request,
) (datatransfer.Response, error) {
	return answer[datatransfer.Response](c, ocpp21j.ActionDataTransfer)
}

func (c csms) SignCertificate(
	context.Context, ocpp21j.ChargingStationIdentity, signcertificate.Request,
) (signcertificate.Response, error) {
	return answer[signcertificate.Response](c, ocpp21j.ActionSignCertificate)
}

func (c csms) TransactionEvent(
	context.Context, ocpp21j.ChargingStationIdentity,
	transactionevent.Request,
) (transactionevent.Response, error) {
	return answer[transactionevent.Response](c, ocpp21j.ActionTransactionEvent)
}

func (c csms) Get15118EVCertificate(
	context.Context, ocpp21j.ChargingStationIdentity,
	get15118evcertificate.Request,
) (get15118evcertificate.Response, error) {
	return answer[get15118evcertificate.Response](
		c, ocpp21j.ActionGet15118EVCertificate,
	)
}

func (c csms) GetCertificateChainStatus(
	context.Context, ocpp21j.ChargingStationIdentity,
	getcertificatechainstatus.Request,
) (getcertificatechainstatus.Response, error) {
	return answer[getcertificatechainstatus.Response](
		c, ocpp21j.ActionGetCertificateChainStatus,
	)
}

func (c csms) GetCertificateStatus(
	context.Context, ocpp21j.ChargingStationIdentity,
	getcertificatestatus.Request,
) (getcertificatestatus.Response, error) {
	return answer[getcertificatestatus.Response](
		c, ocpp21j.ActionGetCertificateStatus,
	)
}

func (c csms) NotifyEVChargingNeeds(
	context.Context, ocpp21j.ChargingStationIdentity,
	notifyevchargingneeds.Request,
) (notifyevchargingneeds.Response, error) {
	return answer[notifyevchargingneeds.Response](
		c, ocpp21j.ActionNotifyEVChargingNeeds,
	)
}

func (c csms) NotifyEVChargingSchedule(
	context.Context, ocpp21j.ChargingStationIdentity,
	notifyevchargingschedule.Request,
) (notifyevchargingschedule.Response, error) {
	return answer[notifyevchargingschedule.Response](
		c, ocpp21j.ActionNotifyEVChargingSchedule,
	)
}

func (c csms) NotifySettlement(
	context.Context, ocpp21j.ChargingStationIdentity,
	notifysettlement.Request,
) (notifysettlement.Response, error) {
	return answer[notifysettlement.Response](
		c, ocpp21j.ActionNotifySettlement,
	)
}

func (c csms) OpenPeriodicEventStream(
	context.Context, ocpp21j.ChargingStationIdentity,
	openperiodiceventstream.Request,
) (openperiodiceventstream.Response, error) {
	return answer[openperiodiceventstream.Response](
		c, ocpp21j.ActionOpenPeriodicEventStream,
	)
}

func (c csms) PullDynamicScheduleUpdate(
	context.Context, ocpp21j.ChargingStationIdentity,
	pulldynamicscheduleupdate.Request,
) (pulldynamicscheduleupdate.Response, error) {
	return answer[pulldynamicscheduleupdate.Response](
		c, ocpp21j.ActionPullDynamicScheduleUpdate,
	)
}

func (c csms) VatNumberValidation(
	context.Context, ocpp21j.ChargingStationIdentity,
	vatnumbervalidation.Request,
) (vatnumbervalidation.Response, error) {
	return answer[vatnumbervalidation.Response](
		c, ocpp21j.ActionVatNumberValidation,
	)
}

// booted returns the answer of a CSMS to a BootNotificationRequest.
func booted(status string) string {
	return `{"currentTime":"2026-12-25T00:00:00Z","interval":300,` +
		`"status":"` + status + `"}`
}

// accepting returns a CSMS that accepts everything.
func accepting() csms {
	return csms{
		ocpp21j.ActionAuthorize:        accepted,
		ocpp21j.ActionBootNotification: booted(bootAccepted),
		ocpp21j.ActionDataTransfer:     statusAccepted,
		ocpp21j.ActionSignCertificate:  statusAccepted,
		ocpp21j.ActionTransactionEvent: accepted,

		ocpp21j.ActionGet15118EVCertificate: acceptedWith +
			`"exiResponse":"x"}`,
		ocpp21j.ActionGetCertificateChainStatus: chainStatus(
			"Good", "2026-12-26T00:00:00Z",
		),
		ocpp21j.ActionGetCertificateStatus: acceptedWith +
			`"ocspResult":"x"}`,
		ocpp21j.ActionNotifyEVChargingNeeds:    statusAccepted,
		ocpp21j.ActionNotifyEVChargingSchedule: statusAccepted,
		ocpp21j.ActionNotifySettlement:         `{"receiptId":"R1"}`,
		ocpp21j.ActionOpenPeriodicEventStream:  statusAccepted,
		ocpp21j.ActionPullDynamicScheduleUpdate: acceptedWith +
			`"scheduleUpdate":{"limit":16}}`,
		ocpp21j.ActionVatNumberValidation: `{"vatNumber":"s",` +
			`"evseId":1,"status":"Accepted"}`,
	}
}

// fixture is a Dispatcher with its store.
type fixture struct {
	dispatcher *dispatch.Dispatcher
	store      *memstore.Store
}

func newFixture(csms decider.Decider) fixture {
	store := memstore.New()

	return fixture{
		dispatcher: dispatch.New(dispatch.Config{
			Store:   store,
			Decider: csms,
			Now:     func() time.Time { return time.UnixMilli(now) },
		}),
		store: store,
	}
}

func newCall(
	t *testing.T,
	action ocpp21j.Action,
	payload string,
) ocpp21j.Call {
	t.Helper()

	call, err := ocpp21j.NewCall(
		messageId(t), action, json.RawMessage(payload),
	)
	testutil.NoError(t, err)

	return call
}

// handle returns the payload of the CALLRESULT, or the code of the CALLERROR.
func (f fixture) handle(
	t *testing.T,
	action ocpp21j.Action,
	payload string,
) (string, error) {
	t.Helper()

	message, err := f.dispatcher.HandleCall(
		t.Context(), testutil.Identity(t, stationId),
		newCall(t, action, payload),
	)

	switch reply := message.(type) {
	case ocpp21j.CallResult:
		return string(reply.Payload()), err
	case ocpp21j.CallError:
		return reply.ErrorCode().String(), err
	default:
		t.Fatalf("no reply: %v", message)

		return "", nil
	}
}

// expect fails the test unless the reply is want, with no fault of the CSMS.
func (f fixture) expect(
	t *testing.T,
	action ocpp21j.Action,
	payload, want string,
) {
	t.Helper()

	got, err := f.handle(t, action, payload)
	if err != nil || got != want {
		t.Errorf("%s: got %s, %v; want %s", action, got, err, want)
	}
}

// expectFallback fails the test unless the reply is the fallback, next to the
// fault of a CSMS that gives no answer. Without a Decider there is no fault.
func (f fixture) expectFallback(
	t *testing.T,
	csms decider.Decider,
	action ocpp21j.Action,
	payload, want string,
) {
	t.Helper()

	got, err := f.handle(t, action, payload)
	if (err != nil) != (csms != nil) || got != want {
		t.Errorf("%s: got %s, %v; want %s", action, got, err, want)
	}
}

// expectFault fails the test unless the reply is InternalError, with the fault
// of the CSMS.
func (f fixture) expectFault(
	t *testing.T,
	action ocpp21j.Action,
	payload string,
) {
	t.Helper()

	got, err := f.handle(t, action, payload)
	if got != "InternalError" || err == nil {
		t.Errorf("%s: got %s, %v; want InternalError and the fault", action,
			got, err)
	}
}

// Every message that the engine takes gets the response of the spec, and its
// event holds all its fields.
func TestDispatcher_everyMessage(t *testing.T) {
	t.Parallel()

	for _, action := range []ocpp21j.Action{
		ocpp21j.ActionBootNotification,
		ocpp21j.ActionDataTransfer,
		ocpp21j.ActionFirmwareStatusNotification,
		ocpp21j.ActionLogStatusNotification,
		ocpp21j.ActionMeterValues,
		ocpp21j.ActionNotifyCustomerInformation,
		ocpp21j.ActionNotifyDisplayMessages,
		ocpp21j.ActionNotifyEvent,
		ocpp21j.ActionNotifyMonitoringReport,
		ocpp21j.ActionNotifyReport,
		ocpp21j.ActionReservationStatusUpdate,
		ocpp21j.ActionSecurityEventNotification,
		ocpp21j.ActionStatusNotification,
		ocpp21j.ActionTransactionEvent,
		ocpp21j.ActionBatterySwap,
		ocpp21j.ActionClearedChargingLimit,
		ocpp21j.ActionClosePeriodicEventStream,
		ocpp21j.ActionNotifyChargingLimit,
		ocpp21j.ActionNotifyDERAlarm,
		ocpp21j.ActionNotifyDERStartStop,
		ocpp21j.ActionNotifyEVChargingNeeds,
		ocpp21j.ActionNotifyEVChargingSchedule,
		ocpp21j.ActionNotifyPriorityCharging,
		ocpp21j.ActionNotifySettlement,
		ocpp21j.ActionOpenPeriodicEventStream,
		ocpp21j.ActionPublishFirmwareStatusNotification,
		ocpp21j.ActionReportChargingProfiles,
		ocpp21j.ActionReportDERControl,
	} {
		t.Run(action.String(), func(t *testing.T) {
			t.Parallel()

			fix := newFixture(accepting())
			sample := testutil.Payload(t, root, action.String()+"Request")

			reply, err := fix.handle(t, action, string(sample.Full))
			testutil.NoError(t, err)

			event := fix.onlyEvent(t)
			if event.Action != action {
				t.Fatalf("saved %v", event)
			}

			testutil.CheckJSON(t, event.Request, sample.Full)
			testutil.CheckJSON(t, event.Response, json.RawMessage(reply))
		})
	}
}

// onlyEvent returns the one event in the store.
func (f fixture) onlyEvent(t *testing.T) events.MessageReceived {
	t.Helper()

	for _, saved := range f.store.Events() {
		event, ok := saved.Event.(events.MessageReceived)
		if ok && len(f.store.Events()) == oneEvent &&
			saved.Identity.Value() == stationId {
			return event
		}
	}

	t.Fatalf("saved %v, want one event", f.store.Events())

	return events.MessageReceived{Action: "", Request: nil, Response: nil}
}

func TestDispatcher_answers(t *testing.T) {
	t.Parallel()

	fix := newFixture(accepting())

	fix.expect(t, ocpp21j.ActionBootNotification, bootRequest,
		`{"currentTime":"2026-12-25T10:00:01Z","interval":300,`+
			`"status":"Accepted"}`)
	fix.expect(t, ocpp21j.ActionHeartbeat, empty,
		`{"currentTime":"2026-12-25T10:00:01Z"}`)
	fix.expect(t, ocpp21j.ActionAuthorize, authorizeRequest, accepted)
	fix.expect(t, ocpp21j.ActionTransactionEvent, tokenRequest, accepted)
	fix.expect(t, ocpp21j.ActionDataTransfer, transferRequest,
		statusAccepted)
	fix.expect(t, ocpp21j.ActionSignCertificate, signRequest, statusAccepted)
}

// ADR 0017 of the engine: what the engine sends when the CSMS gives no
// answer.
func TestDispatcher_noAnswerOfTheCsms(t *testing.T) {
	t.Parallel()

	for name, csms := range map[string]decider.Decider{
		"no Decider": nil, "no answer": csms{},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			fix := newFixture(csms)
			fix.expectFallback(t, csms, ocpp21j.ActionSignCertificate,
				signRequest, statusRejected)
			fix.expectFallback(t, csms, ocpp21j.ActionTransactionEvent,
				eventRequest, empty)

			fix.expectFault(t, ocpp21j.ActionAuthorize, authorizeRequest)
			fix.expectFault(t, ocpp21j.ActionTransactionEvent, tokenRequest)
			fix.expectFallback(t, csms, ocpp21j.ActionBootNotification,
				bootRequest,
				`{"currentTime":"2026-12-25T10:00:01Z","interval":15,`+
					`"status":"Pending"}`)
		})
	}
}

func TestDispatcher_dataTransferWithoutAnswer(t *testing.T) {
	t.Parallel()

	newFixture(nil).expect(t, ocpp21j.ActionDataTransfer,
		transferRequest, `{"status":"UnknownVendorId"}`)

	newFixture(csms{}).expectFault(
		t, ocpp21j.ActionDataTransfer, transferRequest,
	)
}

// E01.FR.12: a request with an idToken needs an idTokenInfo.
func TestDispatcher_answerWithoutIdTokenInfo(t *testing.T) {
	t.Parallel()

	newFixture(csms{ocpp21j.ActionTransactionEvent: empty}).expectFault(
		t, ocpp21j.ActionTransactionEvent, tokenRequest,
	)
}

// C02.FR.02: the CSMS accepts a start by button. So the engine does it for a
// CSMS that gives no answer, or one without the idTokenInfo that E01.FR.12 asks
// for, or with another status. The other fields of the answer stay.
func TestDispatcher_noAuthorization(t *testing.T) {
	t.Parallel()

	const (
		blocked = `{"idTokenInfo":{"status":"Blocked"}}`
		cost    = `{"totalCost":1.5,"chargingPriority":2,`
		others  = `"updatedPersonalMessage":{"format":"UTF8","content":"Hi"},` +
			`"updatedPersonalMessageExtra":` +
			`[{"format":"UTF8","content":"Hi"}],` +
			`"transactionLimit":{"maxCost":20}}`
	)

	for name, test := range map[string]struct {
		csms decider.Decider
		want string
	}{
		"no Decider":     {nil, accepted},
		"no answer":      {csms{}, accepted},
		"no idTokenInfo": {transactionEvents(empty), accepted},
		"other fields": {
			transactionEvents(cost + others),
			cost + `"idTokenInfo":{"status":"Accepted"},` + others,
		},
		"another status": {transactionEvents(blocked), accepted},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			newFixture(test.csms).expectFallback(
				t, test.csms, ocpp21j.ActionTransactionEvent, buttonRequest,
				test.want,
			)
		})
	}
}

// transactionEvents returns a CSMS that only answers a TransactionEventRequest.
func transactionEvents(response string) csms {
	return csms{ocpp21j.ActionTransactionEvent: response}
}

// An answer that breaks the spec is a fault of the CSMS, not of the station.
func TestDispatcher_invalidAnswer(t *testing.T) {
	t.Parallel()

	newFixture(csms{ocpp21j.ActionAuthorize: empty}).expectFault(
		t, ocpp21j.ActionAuthorize, authorizeRequest,
	)
}

func TestDispatcher_faultsOfTheStation(t *testing.T) {
	t.Parallel()

	fix := newFixture(nil)
	fix.expect(t, unknownAction, empty, "NotImplemented")
	fix.expect(t, ocpp21j.ActionReset, empty, "NotSupported")
	fix.expect(t, ocpp21j.ActionHeartbeat, `{"a":1}`, "ProtocolError")
	fix.expect(t, ocpp21j.ActionStatusNotification, empty,
		"OccurrenceConstraintViolation")
}

// messageId returns the message ID of the CALLs that a fixture handles.
func messageId(t *testing.T) ocpp21j.MessageId {
	t.Helper()

	id, err := ocpp21j.NewMessageId("m1")
	testutil.NoError(t, err)

	return id
}

// checkRefused compares the one saved event with want. The ErrorDescription of
// want is a part of that of the event.
func checkRefused(
	t *testing.T, saved []events.Record, want events.CallRefused,
) {
	t.Helper()

	if len(saved) != oneEvent {
		t.Fatalf("saved %v, want one event", saved)
	}

	record := saved[0] //nolint:revive // the first event

	got, ok := record.Event.(events.CallRefused)
	if !ok || record.Identity.Value() != stationId ||
		!strings.Contains(got.ErrorDescription, want.ErrorDescription) {
		t.Errorf("saved %+v, want %+v", record, want)
	}

	want.ErrorDescription = got.ErrorDescription
	if !reflect.DeepEqual(got, want) {
		t.Errorf("saved %+v, want %+v", got, want)
	}
}

// A refused CALL leaves an event with the payload as the Charging Station sent
// it, so a message that the station discards is not lost (E13.FR.04).
func TestDispatcher_callRefused(t *testing.T) {
	t.Parallel()

	for name, test := range map[string]struct {
		action  ocpp21j.Action
		payload string
		code    ocpp21j.ErrorCode
		// fault is a part of the errorDescription.
		fault string
	}{
		"payload breaks a rule": {
			ocpp21j.ActionHeartbeat, `{"vendorNote": 1}`,
			ocpp21j.ErrorCodeProtocolError, "vendorNote",
		},
		"unknown Action": {
			unknownAction, `{"cups":2}`,
			ocpp21j.ErrorCodeNotImplemented, "not known",
		},
		"Action without handler": {
			ocpp21j.ActionReset, `{"type":"Immediate"}`,
			ocpp21j.ErrorCodeNotSupported, "not supported",
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			fix := newFixture(nil)
			fix.expect(t, test.action, test.payload, test.code.String())

			checkRefused(t, fix.store.Events(), events.CallRefused{
				Action: test.action, MessageId: messageId(t),
				ErrorCode: test.code, ErrorDescription: test.fault,
				Payload: json.RawMessage(test.payload),
			})
		})
	}
}

// B02.FR.09: in status Pending the station may send only a
// BootNotificationRequest and the messages that the CSMS asked for.
func TestDispatcher_pending(t *testing.T) {
	t.Parallel()

	fix := newFixture(csms{
		ocpp21j.ActionBootNotification: booted("Pending"),
		ocpp21j.ActionSignCertificate:  statusRejected,
	})
	fix.expect(t, ocpp21j.ActionStatusNotification, statusRequest, empty)

	_, err := fix.handle(t, ocpp21j.ActionBootNotification, bootRequest)
	testutil.NoError(t, err)

	fix.expect(t, ocpp21j.ActionStatusNotification, statusRequest,
		securityError)

	fix.sending(t, ocpp21j.ActionTriggerMessage,
		triggerStatus)
	fix.expect(t, ocpp21j.ActionStatusNotification, statusRequest, empty)

	report := string(testutil.Payload(t, root, "NotifyReportRequest").Minimal)
	fix.expect(t, ocpp21j.ActionNotifyReport, report, securityError)
	fix.sending(t, ocpp21j.ActionGetBaseReport,
		`{"requestId":1,"reportBase":"FullInventory"}`)
	fix.sending(t, ocpp21j.ActionReset, `{"type":"Immediate"}`)
	fix.expect(t, ocpp21j.ActionNotifyReport, report, empty)

	fix.expect(t, ocpp21j.ActionSignCertificate, signRequest,
		securityError)
	fix.sending(t, ocpp21j.ActionTriggerMessage,
		`{"requestedMessage":"SignV2G20Certificate"}`)
	fix.expect(t, ocpp21j.ActionSignCertificate, signRequest,
		statusRejected)
}

// In status Rejected the station may send only a BootNotificationRequest
// (B03.FR.07), and the CSMS sends nothing (B03.FR.03).
func TestDispatcher_rejected(t *testing.T) {
	t.Parallel()

	fix := newFixture(csms{
		ocpp21j.ActionBootNotification: booted("Rejected"),
	})

	_, err := fix.handle(t, ocpp21j.ActionBootNotification, bootRequest)
	testutil.NoError(t, err)

	err = fix.dispatcher.Sending(t.Context(), testutil.Identity(t, stationId),
		newCall(t, ocpp21j.ActionTriggerMessage,
			triggerStatus))
	if !errors.Is(err, dispatch.ErrNotAccepted) {
		t.Errorf("Sending: %v, want ErrNotAccepted", err)
	}

	fix.expect(t, ocpp21j.ActionStatusNotification, statusRequest,
		securityError)
}

// EnterService and Gradients exist only as default controls (R04.FR.14), so the
// Dispatcher refuses them as scheduled controls.
func TestDispatcher_Sending_defaultControls(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		payload string
		want    error
	}{
		"default EnterService": {
			`{"isDefault":true,"controlId":"C1","controlType":"EnterService"}`,
			nil,
		},
		"scheduled EnterService": {
			`{"isDefault":false,"controlId":"C1","controlType":"EnterService"}`,
			dispatch.ErrInvalidCall,
		},
		"scheduled Gradients": {
			`{"isDefault":false,"controlId":"C1","controlType":"Gradients"}`,
			dispatch.ErrInvalidCall,
		},
		"scheduled FreqDroop": {
			`{"isDefault":false,"controlId":"C1","controlType":"FreqDroop"}`,
			nil,
		},
		"no controlId": {
			`{"isDefault":true,"controlType":"EnterService"}`,
			dispatch.ErrInvalidCall,
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			fix := newFixture(csms{
				ocpp21j.ActionBootNotification: booted(bootAccepted),
			})

			_, err := fix.handle(
				t, ocpp21j.ActionBootNotification, bootRequest,
			)
			testutil.NoError(t, err)

			err = fix.dispatcher.Sending(t.Context(),
				testutil.Identity(t, stationId),
				newCall(t, ocpp21j.ActionSetDERControl, test.payload))
			if !errors.Is(err, test.want) {
				t.Errorf("got %v, want %v", err, test.want)
			}
		})
	}
}

// The Dispatcher refuses a ClearChargingProfileRequest that breaks the rules of
// the CSMS (K10.FR.02 and K10.FR.06).
func TestDispatcher_Sending_clearChargingProfile(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		payload string
		want    error
	}{
		"by id":          {`{"chargingProfileId":1}`, nil},
		"by EVSE":        {`{"chargingProfileCriteria":{"evseId":1}}`, nil},
		"by stack level": {`{"chargingProfileCriteria":{"stackLevel":0}}`, nil},
		"by purpose": {
			`{"chargingProfileCriteria":` +
				`{"chargingProfilePurpose":"TxProfile"}}`,
			nil,
		},
		"nothing": {`{}`, dispatch.ErrInvalidCall},
		"criteria with customData only": {
			`{"chargingProfileCriteria":{"customData":{"vendorId":"v"}}}`,
			dispatch.ErrInvalidCall,
		},
		"by id and by criteria": {
			`{"chargingProfileId":1,"chargingProfileCriteria":{"evseId":1}}`,
			dispatch.ErrInvalidCall,
		},
		"wrong type": {`{"chargingProfileId":"1"}`, dispatch.ErrInvalidCall},
		"an external constraint": {
			`{"chargingProfileCriteria":{"chargingProfilePurpose":` +
				`"ChargingStationExternalConstraints"}}`,
			dispatch.ErrInvalidCall,
		},
		"a local profile": {
			`{"chargingProfileCriteria":{"evseId":1,` +
				`"chargingProfilePurpose":"LocalGeneration"}}`,
			dispatch.ErrInvalidCall,
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			fix := newFixture(csms{
				ocpp21j.ActionBootNotification: booted(bootAccepted),
			})

			_, err := fix.handle(
				t, ocpp21j.ActionBootNotification, bootRequest,
			)
			testutil.NoError(t, err)

			err = fix.dispatcher.Sending(t.Context(),
				testutil.Identity(t, stationId),
				newCall(t, ocpp21j.ActionClearChargingProfile, test.payload))
			if !errors.Is(err, test.want) {
				t.Errorf("got %v, want %v", err, test.want)
			}
		})
	}
}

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

// brokenStore fails to load or to save a Charging Station.
type brokenStore struct {
	*memstore.Store

	loadErr error
}

func (b brokenStore) ChargingStation(
	ctx context.Context,
	identity ocpp21j.ChargingStationIdentity,
) (chargingstation.ChargingStation, error) {
	if b.loadErr != nil {
		return chargingstation.ChargingStation{}, b.loadErr
	}

	//nolint:wrapcheck // a test double
	return b.Store.ChargingStation(ctx, identity)
}

func (brokenStore) SaveChargingStation(
	context.Context, chargingstation.ChargingStation, ...events.Record,
) error {
	return errBroken
}

func (brokenStore) SaveEvents(context.Context, ...events.Record) error {
	return errBroken
}

// A message that was not saved is not acknowledged.
func TestDispatcher_storeFails(t *testing.T) {
	t.Parallel()

	for name, loadErr := range map[string]error{
		"load": errBroken, "save": nil,
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			fix := newFixture(nil)
			fix.dispatcher = dispatch.New(dispatch.Config{
				Store:   brokenStore{Store: fix.store, loadErr: loadErr},
				Decider: nil,
				Now:     nil,
			})

			fix.expectFault(
				t, ocpp21j.ActionStatusNotification, statusRequest,
			)
			fix.expectFault(t, unknownAction, empty)
		})
	}
}

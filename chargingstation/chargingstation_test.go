//go:build !functional && !integration

package chargingstation_test

import (
	"encoding/json"
	"errors"
	"slices"
	"strconv"
	"testing"
	"time"

	"github.com/evcorehq/ocpp21/chargingstation"
	"github.com/evcorehq/ocpp21j"
	"github.com/evcorehq/ocpp21messages/bootnotification"
	"github.com/evcorehq/ocpp21messages/metervalues"
	"github.com/evcorehq/ocpp21messages/statusnotification"
	types "github.com/evcorehq/ocpp21types"
)

const (
	early = "2026-12-25T10:00:00Z"
	late  = "2026-12-25T11:00:00Z"
	// The EVSEs of the tests. EVSE 0 is the grid connection.
	grid, first, second = "0", "1", "2"
	// callId is the message ID of a CALL of the CSMS.
	callId = "m1"
	// reportId and otherId are requestIds.
	reportId, otherId = 7, 8
	gotWant           = "%s: got %t, want %t"
)

//nolint:ireturn // Q is a type parameter, not an interface.
func request[Q ocpp21j.RequestPayload](t *testing.T, text string) Q {
	t.Helper()

	decoded, err := ocpp21j.DecodeRequest[Q](json.RawMessage(text))
	if err != nil {
		t.Fatalf("%s: %v", text, err)
	}

	return decoded
}

func boot(
	t *testing.T,
	station chargingstation.ChargingStation,
	status types.RegistrationStatusEnumType,
) chargingstation.ChargingStation {
	t.Helper()

	booted, err := station.Boot(request[bootnotification.Request](t,
		`{"reason":"PowerUp","chargingStation":`+
			`{"model":"M1","vendorName":"V1"}}`), status)
	if err != nil {
		t.Fatal(err)
	}

	return booted
}

func TestChargingStation_Boot(t *testing.T) {
	t.Parallel()

	station := chargingstation.New(ocpp21j.ChargingStationIdentity{})
	if _, booted := station.LastBoot(); booted {
		t.Error("a new station has booted")
	}

	booted := boot(t, station, types.RegistrationStatusEnumTypeAccepted)

	last, found := booted.LastBoot()
	if !found || last.ChargingStation().Model().Value() != "M1" ||
		booted.RegistrationStatus() != "Accepted" {
		t.Errorf("got %v, %s", last, booted.RegistrationStatus())
	}

	_, err := booted.Boot(last, "Maybe")
	if !errors.Is(err, chargingstation.ErrInvalidRegistrationStatus) {
		t.Errorf("got %v, want ErrInvalidRegistrationStatus", err)
	}
}

// told returns the instruction to send a message with the Action.
func told(
	messageId string,
	action ocpp21j.Action,
	once bool,
) chargingstation.Instruction {
	return chargingstation.Instruction{
		MessageId: messageId, Message: about(action, reportId),
		Once: once, Accepted: false,
		Done: nil, Events: nil, Connectors: nil,
	}
}

// about returns a message with the Action and the requestId.
func about(action ocpp21j.Action, requestId int32) chargingstation.Message {
	return chargingstation.Message{
		Action: action, RequestId: &requestId, EvseId: nil, ConnectorId: nil,
		CertificateType: "", TransactionId: nil, SeqNo: nil,
	}
}

// accepted returns the station after it accepted the instruction.
func accepted(
	t *testing.T,
	station chargingstation.ChargingStation,
	instruction chargingstation.Instruction,
) chargingstation.ChargingStation {
	t.Helper()

	station, changed := station.Trigger(instruction).Accept(
		instruction.MessageId,
	)
	if !changed {
		t.Fatalf("%s is not noted", instruction.MessageId)
	}

	return station
}

// B01.FR.10, B02.FR.09 and B03.FR.07.
func TestChargingStation_MaySend(t *testing.T) {
	t.Parallel()

	const report = ocpp21j.ActionNotifyReport

	station := chargingstation.New(ocpp21j.ChargingStationIdentity{})
	pending := boot(t, station, types.RegistrationStatusEnumTypePending)
	rejected := boot(t, station, types.RegistrationStatusEnumTypeRejected)
	asked := pending.Trigger(told(callId, report, false))
	refused, _ := asked.Refuse(callId)
	instructed := accepted(t, pending, told(callId, report, false))

	for name, test := range map[string]struct {
		station chargingstation.ChargingStation
		action  ocpp21j.Action
		want    bool
	}{
		"never booted": {station, report, true},
		"accepted": {
			boot(t, asked, types.RegistrationStatusEnumTypeAccepted), report,
			true,
		},
		"pending":          {pending, report, false},
		"pending, boot":    {pending, ocpp21j.ActionBootNotification, true},
		"not answered":     {asked, report, false},
		"refused":          {refused, report, false},
		"instructed":       {instructed, report, true},
		"another message":  {instructed, ocpp21j.ActionHeartbeat, false},
		"pending again":    {boot(t, instructed, "Pending"), report, true},
		"rejected":         {rejected, report, false},
		"rejected later":   {boot(t, instructed, "Rejected"), report, false},
		"rejected, reboot": {rejected, ocpp21j.ActionBootNotification, true},
	} {
		got := test.station.MaySend(about(test.action, reportId))
		if got != test.want {
			t.Errorf(gotWant, name, got, test.want)
		}
	}

	kept := rejected.Trigger(told(callId, report, false)).Triggered()
	if kept != nil {
		t.Errorf("a rejected station keeps %v", kept)
	}
}

// An instruction for one message ends with it. One for a report ends with the
// last part of that report.
func TestChargingStation_Sent(t *testing.T) {
	t.Parallel()

	const (
		beat   = ocpp21j.ActionHeartbeat
		report = ocpp21j.ActionNotifyReport
		values = ocpp21j.ActionMeterValues
	)

	pending := boot(t, chargingstation.New(ocpp21j.ChargingStationIdentity{}),
		types.RegistrationStatusEnumTypePending)

	for name, test := range map[string]struct {
		instruction chargingstation.Instruction
		requestId   int32
		ends        bool
	}{
		"one message":    {told(callId, beat, true), reportId, true},
		"more messages":  {told(callId, values, false), reportId, false},
		"report":         {told(callId, report, false), reportId, true},
		"another report": {told(callId, report, false), otherId, false},
	} {
		asked := test.instruction.Message
		sent := about(asked.Action, test.requestId)

		station, changed := accepted(t, pending, test.instruction).Sent(sent)
		if changed != test.ends || station.MaySend(asked) == test.ends {
			t.Errorf("%s: changed %t, may send %t", name, changed,
				station.MaySend(asked))
		}
	}
}

// A CALL for every EVSE asks each of them for one message (F06.FR.11). A second
// one is not triggered (B02.FR.09).
func TestChargingStation_Sent_everyEVSE(t *testing.T) {
	t.Parallel()

	const one, two = 1, 2

	station := accepted(t, boot(t,
		chargingstation.New(ocpp21j.ChargingStationIdentity{}),
		types.RegistrationStatusEnumTypePending,
	), everyEVSE())

	sent := everyEVSE().Message
	sent.EvseId = new(int32(one))

	station, changed := station.Sent(sent)
	if !changed || station.MaySend(sent) {
		t.Errorf("EVSE 1 may send again: %+v", station.Triggered())
	}

	sent.EvseId = new(int32(two))
	if !station.MaySend(sent) {
		t.Errorf("EVSE 2 may not send: %+v", station.Triggered())
	}
}

// An EVSE sends its message before the status is Pending. The others may still
// send theirs while it is Pending, and the first one not again.
func TestChargingStation_Sent_everyEVSEBeforePending(t *testing.T) {
	t.Parallel()

	const one, two = 1, 2

	sent := everyEVSE().Message
	sent.EvseId = new(int32(one))

	station, _ := accepted(t,
		chargingstation.New(ocpp21j.ChargingStationIdentity{}), everyEVSE(),
	).Sent(sent)
	station = boot(t, station, types.RegistrationStatusEnumTypePending)

	if station.MaySend(sent) {
		t.Errorf("EVSE 1 may send again: %+v", station.Triggered())
	}

	sent.EvseId = new(int32(two))
	if !station.MaySend(sent) {
		t.Errorf("EVSE 2 may not send: %+v", station.Triggered())
	}
}

// Outside Pending the Charging Station needs no instruction, so a message that
// names no EVSE ends one. It does not count in a later Pending (B02.FR.09).
func TestChargingStation_Sent_beforePending(t *testing.T) {
	t.Parallel()

	for _, action := range []ocpp21j.Action{
		ocpp21j.ActionMeterValues, ocpp21j.ActionSignCertificate,
	} {
		sent := chargingstation.Message{
			Action: action, RequestId: nil, EvseId: nil, ConnectorId: nil,
			CertificateType: "", TransactionId: nil, SeqNo: nil,
		}
		asked := everyEVSE()
		asked.Message = sent

		station, changed := accepted(t,
			chargingstation.New(ocpp21j.ChargingStationIdentity{}), asked,
		).Sent(sent)
		if !changed {
			t.Errorf("%s: the instruction is not over", action)
		}

		station = boot(t, station, types.RegistrationStatusEnumTypePending)
		if station.MaySend(sent) {
			t.Errorf("%s: a pending station may send it again", action)
		}
	}
}

// An accepted Charging Station answers a trigger for every EVSE with the
// message of one of them. Nothing of it is left for a later Pending
// (B02.FR.09).
func TestChargingStation_Sent_everyEVSEWhenAccepted(t *testing.T) {
	t.Parallel()

	const one, two = 1, 2

	sent := everyEVSE().Message
	sent.EvseId = new(int32(one))

	station, changed := accepted(t, boot(t,
		chargingstation.New(ocpp21j.ChargingStationIdentity{}),
		types.RegistrationStatusEnumTypeAccepted,
	), everyEVSE()).Sent(sent)
	if !changed {
		t.Error("the trigger is not over")
	}

	station = boot(t, station, types.RegistrationStatusEnumTypePending)

	sent.EvseId = new(int32(two))
	if station.MaySend(sent) {
		t.Error("a pending station may send for EVSE 2")
	}
}

// everyEVSE returns the instruction to send the MeterValues of every EVSE.
func everyEVSE() chargingstation.Instruction {
	return chargingstation.Instruction{
		MessageId: callId, Once: false, Accepted: false,
		Done: nil, Events: nil, Connectors: nil,
		Message: chargingstation.Message{
			Action: ocpp21j.ActionMeterValues, RequestId: nil,
			EvseId: nil, ConnectorId: nil,
			CertificateType: "", TransactionId: nil, SeqNo: nil,
		},
	}
}

// An older version kept the EVSE of each StatusNotificationRequest, and not its
// connector. That EVSE is done.
func TestChargingStation_MaySend_statusOfOlderVersion(t *testing.T) {
	t.Parallel()

	const one, two = int32(1), int32(2)

	pending := boot(t, chargingstation.New(ocpp21j.ChargingStationIdentity{}),
		types.RegistrationStatusEnumTypePending)
	message := chargingstation.Message{
		Action: ocpp21j.ActionStatusNotification, RequestId: nil,
		EvseId: nil, ConnectorId: nil, CertificateType: "", TransactionId: nil,
		SeqNo: nil,
	}
	station := accepted(t, pending, chargingstation.Instruction{
		MessageId: callId, Message: message, Once: false, Accepted: false,
		Done: []int32{one}, Events: nil, Connectors: nil,
	})

	message.ConnectorId = new(one)

	message.EvseId = new(one)
	if station.MaySend(message) {
		t.Error("the station may send for EVSE 1 again")
	}

	message.EvseId = new(two)
	if !station.MaySend(message) {
		t.Error("the station may not send for EVSE 2")
	}
}

// An instruction for one connector does not cover another one. A message that
// names no connector can be about the one that the CSMS asked for.
func TestChargingStation_MaySend_connector(t *testing.T) {
	t.Parallel()

	const (
		one, two  = int32(1), int32(2)
		connector = ocpp21j.ActionStatusNotification
	)

	status := func(evse, connectorId *int32) chargingstation.Message {
		return chargingstation.Message{
			Action: connector, RequestId: nil,
			EvseId: evse, ConnectorId: connectorId,
			CertificateType: "", TransactionId: nil, SeqNo: nil,
		}
	}

	pending := boot(t, chargingstation.New(ocpp21j.ChargingStationIdentity{}),
		types.RegistrationStatusEnumTypePending)
	station := accepted(t, pending, chargingstation.Instruction{
		MessageId: callId, Message: status(new(one), new(two)),
		Once: true, Accepted: false,
		Done: nil, Events: nil, Connectors: nil,
	})
	every := accepted(t, pending, chargingstation.Instruction{
		MessageId: callId, Message: status(nil, nil),
		Once: false, Accepted: false,
		Done: nil, Events: nil, Connectors: nil,
	})

	for name, test := range map[string]struct {
		message chargingstation.Message
		want    bool
	}{
		"the connector":     {status(new(one), new(two)), true},
		"another connector": {status(new(one), new(one)), false},
		"another EVSE":      {status(new(two), new(two)), false},
		"no connector":      {status(nil, nil), true},
	} {
		if got := station.MaySend(test.message); got != test.want {
			t.Errorf(gotWant, name, got, test.want)
		}

		if !every.MaySend(test.message) {
			t.Errorf("%s: not one of every connector", name)
		}
	}
}

// A trigger for one certificate does not cover a request for another one. The
// field is optional in the request (A02.FR.13).
func TestChargingStation_MaySend_certificateType(t *testing.T) {
	t.Parallel()

	const (
		none    = types.CertificateSigningUseEnumType("")
		station = types.CertificateSigningUseEnumTypeChargingStationCertificate
		vehicle = types.CertificateSigningUseEnumTypeV2GCertificate
	)

	pending := boot(t, chargingstation.New(ocpp21j.ChargingStationIdentity{}),
		types.RegistrationStatusEnumTypePending)

	for name, test := range map[string]struct {
		asked, sent types.CertificateSigningUseEnumType
		want        bool
	}{
		"the same":        {station, station, true},
		"another one":     {station, vehicle, false},
		"none named":      {vehicle, none, true},
		"every one asked": {none, vehicle, true},
	} {
		instruction := told(callId, ocpp21j.ActionSignCertificate, true)
		instruction.CertificateType = test.asked

		message := instruction.Message
		message.CertificateType = test.sent

		got := accepted(t, pending, instruction).MaySend(message)
		if got != test.want {
			t.Errorf("%s: got %t, want %t", name, got, test.want)
		}
	}
}

// A message ID can come again on a new connection. The answer then belongs to
// the new CALL.
func TestChargingStation_Trigger_sameMessageId(t *testing.T) {
	t.Parallel()

	pending := boot(t, chargingstation.New(ocpp21j.ChargingStationIdentity{}),
		types.RegistrationStatusEnumTypePending)
	station := accepted(t,
		pending.Trigger(told(callId, ocpp21j.ActionHeartbeat, true)),
		told(callId, ocpp21j.ActionMeterValues, true),
	)

	if station.MaySend(about(ocpp21j.ActionHeartbeat, reportId)) ||
		!station.MaySend(about(ocpp21j.ActionMeterValues, reportId)) {
		t.Errorf("the instructions are %+v", station.Triggered())
	}
}

// A station that never answers does not fill the store.
func TestChargingStation_Trigger_bounded(t *testing.T) {
	t.Parallel()

	const calls, most, last = 100, 64, 63

	station := boot(t, chargingstation.New(ocpp21j.ChargingStationIdentity{}),
		types.RegistrationStatusEnumTypePending)

	for call := range calls {
		station = station.Trigger(
			told(strconv.Itoa(call), ocpp21j.ActionHeartbeat, true),
		)
	}

	kept := station.Triggered()
	if len(kept) != most || kept[last].MessageId != "99" {
		t.Errorf("got %d, the last is %v", len(kept), kept[last])
	}
}

// What the station accepted stays while later instructions get no answer.
func TestChargingStation_Trigger_keepsAccepted(t *testing.T) {
	t.Parallel()

	const calls = 100

	report := told(callId, ocpp21j.ActionNotifyReport, false)
	station := accepted(t, boot(t,
		chargingstation.New(ocpp21j.ChargingStationIdentity{}),
		types.RegistrationStatusEnumTypePending,
	), report)

	for call := range calls {
		station = station.Trigger(
			told(strconv.Itoa(call), ocpp21j.ActionHeartbeat, true),
		)
	}

	if !station.MaySend(report.Message) {
		t.Errorf("the station lost its report: %+v", station.Triggered())
	}
}

// An instruction without a requestId stands for every report, so the end of one
// report does not end it.
func TestChargingStation_Sent_everyReport(t *testing.T) {
	t.Parallel()

	report := told(callId, ocpp21j.ActionNotifyReport, false)
	report.RequestId = nil
	station := accepted(t, boot(t,
		chargingstation.New(ocpp21j.ChargingStationIdentity{}),
		types.RegistrationStatusEnumTypePending,
	), report)

	sent := report.Message
	sent.RequestId = new(int32(reportId))

	station, changed := station.Sent(sent)
	if changed || !station.MaySend(report.Message) {
		t.Errorf("the instructions are %+v", station.Triggered())
	}
}

// A new instruction finds room when the station accepted all the others.
func TestChargingStation_Trigger_full(t *testing.T) {
	t.Parallel()

	const calls = 100

	station := boot(t, chargingstation.New(ocpp21j.ChargingStationIdentity{}),
		types.RegistrationStatusEnumTypePending)

	for call := range calls {
		messageId := strconv.Itoa(call)

		var taken bool

		station, taken = station.Trigger(
			told(messageId, ocpp21j.ActionMeterValues, false),
		).Accept(messageId)
		if !taken {
			t.Fatalf("instruction %d is lost", call)
		}
	}
}

// A caller cannot change an instruction that the station keeps.
func TestChargingStation_Triggered_isCopy(t *testing.T) {
	t.Parallel()

	const asked, other = 1, 2

	instruction := told(callId, ocpp21j.ActionMeterValues, true)
	instruction.EvseId = new(int32(asked))
	instruction.Done = []int32{asked}

	station := boot(t, chargingstation.New(ocpp21j.ChargingStationIdentity{}),
		types.RegistrationStatusEnumTypePending).Trigger(instruction)

	*instruction.EvseId = other
	copy(instruction.Done, []int32{other})

	if station.Triggered() == nil {
		t.Fatal("the instruction is lost")
	}

	for _, kept := range station.Triggered() {
		*kept.EvseId = other
		copy(kept.Done, []int32{other})
	}

	for _, kept := range station.Triggered() {
		if *kept.EvseId != asked || !slices.Equal(kept.Done, []int32{asked}) {
			t.Errorf("got EVSE %d, done %d; want %d for both",
				*kept.EvseId, kept.Done, asked)
		}
	}
}

// B02.FR.05 and B03.FR.03.
func TestChargingStation_MayReceive(t *testing.T) {
	t.Parallel()

	const (
		trigger = ocpp21j.ActionTriggerMessage
		start   = ocpp21j.ActionRequestStartTransaction
		stop    = ocpp21j.ActionRequestStopTransaction
	)

	station := chargingstation.New(ocpp21j.ChargingStationIdentity{})
	pending := boot(t, station, types.RegistrationStatusEnumTypePending)
	rejected := boot(t, station, types.RegistrationStatusEnumTypeRejected)
	accepted := boot(t, rejected, types.RegistrationStatusEnumTypeAccepted)

	for name, test := range map[string]struct {
		station chargingstation.ChargingStation
		action  ocpp21j.Action
		want    bool
	}{
		"never booted":   {station, start, true},
		"accepted":       {accepted, start, true},
		"pending":        {pending, trigger, true},
		"pending, start": {pending, start, false},
		"pending, stop":  {pending, stop, false},
		"rejected":       {rejected, trigger, false},
	} {
		if got := test.station.MayReceive(test.action); got != test.want {
			t.Errorf(gotWant, name, got, test.want)
		}
	}
}

func status(t *testing.T, at, evse, value string) statusnotification.Request {
	t.Helper()

	return request[statusnotification.Request](t, `{"timestamp":"`+at+
		`","connectorStatus":"`+value+`","evseId":`+evse+`,"connectorId":1}`)
}

// A Charging Station reports the current status (B04.FR.01, B04.FR.02), so the
// last report counts, also when its clock went back in between.
func TestChargingStation_ReportStatus(t *testing.T) {
	t.Parallel()

	station := chargingstation.New(ocpp21j.ChargingStationIdentity{}).
		ReportStatus(status(t, late, second, "Occupied"), time.Now()).
		ReportStatus(status(t, early, first, "Available"), time.Now()).
		ReportStatus(status(t, early, second, "Faulted"), time.Now()).
		ReportStatus(status(t, late, first, "Reserved"), time.Now())

	reports := station.Statuses()

	got := make([]string, len(reports))
	for index, report := range reports {
		got[index] = string(report.Request.ConnectorStatus())
	}

	if want := []string{"Reserved", "Faulted"}; !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func meter(t *testing.T, at, evse string) metervalues.Request {
	t.Helper()

	return request[metervalues.Request](t, `{"evseId":`+evse+
		`,"meterValue":[{"timestamp":"`+at+`","sampledValue":[{"value":1}]}]}`)
}

// A station that sets a fast clock back (B01.FR.06, G02.FR.06) sends new meter
// values with older timestamps. The last ones count.
func TestChargingStation_RecordMeterValues(t *testing.T) {
	t.Parallel()

	const gap = " "

	station := chargingstation.New(ocpp21j.ChargingStationIdentity{}).
		RecordMeterValues(meter(t, late, first)).
		RecordMeterValues(meter(t, early, first)).
		RecordMeterValues(meter(t, early, grid))

	var got []string

	for _, kept := range station.MeterValues() {
		for _, value := range kept.MeterValue() {
			got = append(got, kept.EvseId().String()+gap+
				value.Timestamp().String())
		}
	}

	want := []string{grid + gap + early, first + gap + early}
	if !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

// A TransactionEventRequest names its EVSE only once (E01.FR.16). So an event
// without one can be for a trigger of one EVSE or for a trigger of every EVSE.
// The Charging Station may send all events that the triggers asked for, in any
// order, and no other one (B02.FR.02 and B02.FR.09).
func TestChargingStation_Sent_eventWithoutEVSE(t *testing.T) {
	t.Parallel()

	const (
		firstEvent, secondEvent = "T1", "T2"
		firstId, secondId       = 1, 2
	)

	one, two := new(int32(firstId)), new(int32(secondId))

	for name, test := range map[string]struct {
		asked []*int32
		sent  []chargingstation.Message
	}{
		"every EVSE, then one": {
			asked: []*int32{nil, two},
			sent: []chargingstation.Message{
				event(firstEvent, nil), event(secondEvent, two),
				event(secondEvent, nil),
			},
		},
		"one EVSE, then every one": {
			asked: []*int32{two, nil},
			sent: []chargingstation.Message{
				event(firstEvent, nil), event(secondEvent, nil),
				event(secondEvent, two),
			},
		},
		"two EVSEs, the last one first": {
			asked: []*int32{one, two},
			sent: []chargingstation.Message{
				event(secondEvent, nil), event(firstEvent, one),
			},
		},
		"one EVSE twice": {
			asked: []*int32{two, two},
			sent: []chargingstation.Message{
				event(secondEvent, nil), event(secondEvent, two),
			},
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			station := sendsAll(t, askedForEvents(t, test.asked), test.sent)

			if slices.ContainsFunc(test.sent, station.MaySend) {
				t.Errorf("one more may go: %+v", station.Triggered())
			}
		})
	}
}

// An event without its EVSE leaves it open which trigger is over. A trigger
// that comes after it must not change that: the Charging Station may still send
// every event that the triggers asked for, and no other one (B02.FR.02 and
// B02.FR.09).
func TestChargingStation_Sent_triggerAfterEventWithoutEVSE(t *testing.T) {
	t.Parallel()

	const (
		event1, event2, event3    = "T1", "T2", "T3"
		firstId, secondId, lastId = 1, 2, 3
	)

	one, two := new(int32(firstId)), new(int32(secondId))
	three := new(int32(lastId))

	// The station accepted triggers for EVSE 1 and 2, and sent an event of EVSE
	// 1 that did not name it.
	for name, test := range map[string]struct {
		asked *int32
		sent  []chargingstation.Message
	}{
		"the EVSE of the new trigger comes first": {
			asked: three,
			sent: []chargingstation.Message{
				event(event3, three), event(event2, two),
			},
		},
		"the event of the new trigger names no EVSE": {
			asked: three,
			sent: []chargingstation.Message{
				event(event3, nil), event(event2, two),
			},
		},
		"the new trigger is for every EVSE": {
			asked: nil,
			sent: []chargingstation.Message{
				event(event3, three), event(event2, nil), event(event2, two),
			},
		},
		"every EVSE, and the other event names its EVSE": {
			asked: nil,
			sent: []chargingstation.Message{
				event(event1, one), event(event2, two), event(event2, two),
			},
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			station := sendsAll(t,
				askedForEvents(t, []*int32{one, two}),
				[]chargingstation.Message{event(event1, nil)},
			)
			station = asksForEvents(t, station, []*int32{test.asked})
			station = sendsAll(t, station, test.sent)

			if slices.ContainsFunc(test.sent, station.MaySend) {
				t.Errorf("one more may go: %+v", station.Triggered())
			}
		})
	}
}

// An event without its EVSE leaves open which trigger is over, and the Charging
// Station may send the events of the other ones only. An event of an EVSE that
// no open trigger names was not requested (B02.FR.09).
func TestChargingStation_MaySend_eventOfOtherEVSE(t *testing.T) {
	t.Parallel()

	const (
		event1, event2            = "T1", "T2"
		firstId, secondId, lastId = 1, 2, 3
	)

	one, two := new(int32(firstId)), new(int32(secondId))
	three := new(int32(lastId))

	// The station accepted the triggers asked, sent an event without its EVSE,
	// accepted the triggers later, and sent the event of then. want says
	// whether EVSE 1, 2 and 3 may send another event, and an event without its
	// EVSE.
	for name, test := range map[string]struct {
		asked, later []*int32
		then         *int32
		want         []bool
	}{
		"an EVSE without a trigger": {
			asked: []*int32{one, one, two}, later: nil, then: one,
			want: []bool{true, true, false, true},
		},
		"the second event of an EVSE with one trigger": {
			asked: []*int32{one, two, one}, later: nil, then: two,
			want: []bool{true, false, false, true},
		},
		"both triggers of the time of the event are over": {
			asked: []*int32{one, two}, later: []*int32{three}, then: one,
			want: []bool{false, false, true, true},
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			station := sendsAll(t,
				askedForEvents(t, test.asked),
				[]chargingstation.Message{event(event1, nil)},
			)
			station = asksForEvents(t, station, test.later)
			station = sendsAll(t, station,
				[]chargingstation.Message{event(event2, test.then)})

			got := maySendEvents(station, []*int32{one, two, three, nil})
			if !slices.Equal(got, test.want) {
				t.Errorf("got %v, want %v: %+v",
					got, test.want, station.Triggered())
			}
		})
	}
}

// A full list of instructions drops the oldest one, and the events that it may
// have for its own. The Charging Station may still send the other events.
func TestChargingStation_Trigger_fullAfterEventWithoutEVSE(t *testing.T) {
	t.Parallel()

	const full, last, evse = 64, 63, 1

	one := new(int32(evse))
	station := sendsAll(t,
		askedForEvents(t, slices.Repeat([]*int32{one}, full)),
		slices.Repeat([]chargingstation.Message{event("T1", nil)}, last),
	)
	station = asksForEvents(t, station, []*int32{one})

	if !station.MaySend(event("T1", one)) {
		t.Errorf("refused: %+v", station.Triggered())
	}
}

// An accepted Charging Station ends a trigger for every EVSE with its first
// event. The instruction stays with that event. So after a boot with the status
// Pending, the Charging Station can send that event again, and no other one.
func TestChargingStation_MaySend_repeatAfterReboot(t *testing.T) {
	t.Parallel()

	const (
		firstEvse, secondEvse, seqNo, nextSeqNo = 1, 2, 4, 5
		event1, event2                          = "T9", "T10"
	)

	one, two := new(int32(firstEvse)), new(int32(secondEvse))
	sent, next := event(event1, one), event(event1, one)
	sent.SeqNo, next.SeqNo = new(int32(seqNo)), new(int32(nextSeqNo))

	station := asksForEvents(t, boot(t,
		chargingstation.New(ocpp21j.ChargingStationIdentity{}),
		types.RegistrationStatusEnumTypeAccepted,
	), []*int32{nil})
	station, _ = station.Sent(sent)
	station = boot(t, station, types.RegistrationStatusEnumTypePending)

	if !station.MaySend(sent) {
		t.Errorf("the repeat may not go: %+v", station.Triggered())
	}

	if station.MaySend(next) || station.MaySend(event(event2, two)) {
		t.Errorf("a new event may go: %+v", station.Triggered())
	}
}

// An instruction for every EVSE can keep more events than a Charging Station
// keeps instructions. When an event ends it, it stays once for each event, and
// the oldest ones go, so that the instructions keep their limit. The Charging
// Station can still send the later events again.
func TestChargingStation_Sent_endedTriggerKeepsLimit(t *testing.T) {
	t.Parallel()

	const (
		limit, seqNo = 64, 1
		// evses is more than the instructions that fit.
		evses = 70
		// gone is the last event that goes, and stays the first one that
		// stays.
		gone, stays = evses - limit, evses - limit + 1
	)

	last := event("last", nil)
	last.SeqNo = new(int32(seqNo))

	messages := make([]chargingstation.Message, evses)
	for index := range messages {
		messages[index] = event(
			"T"+strconv.Itoa(index), new(int32(index+limit)),
		)
		messages[index].SeqNo = new(int32(seqNo))
	}

	station := sendsAll(t, asksForEvents(t,
		chargingstation.New(ocpp21j.ChargingStationIdentity{}),
		[]*int32{nil},
	), slices.Concat(messages, []chargingstation.Message{last}))

	if kept := len(station.Triggered()); kept != limit {
		t.Errorf("kept %d instructions, want %d", kept, limit)
	}

	station = boot(t, station, types.RegistrationStatusEnumTypePending)

	if station.MaySend(messages[gone]) || !station.MaySend(last) ||
		!station.MaySend(messages[stays]) {
		t.Errorf("the repeats: %+v", station.Triggered())
	}
}

// An instruction keeps an event only when it can be the one that asked for
// it. The place of a transaction in an instruction for every EVSE never gets
// free once its event has no other place. So the events of later triggers do
// not add up in the older instructions.
func TestChargingStation_Sent_keepsEventWhereItFits(t *testing.T) {
	t.Parallel()

	const polls = 3

	station := boot(t,
		chargingstation.New(ocpp21j.ChargingStationIdentity{}),
		types.RegistrationStatusEnumTypePending,
	)

	for poll := range polls {
		sent := event("T13", nil)
		sent.SeqNo = new(int32(poll))

		station = sendsAll(t, accepted(t, station, chargingstation.Instruction{
			Message: event("", nil), MessageId: strconv.Itoa(poll),
			Once: false, Accepted: false,
			Done: nil, Events: nil, Connectors: nil,
		}), []chargingstation.Message{sent})
	}

	// each is the number of events that each instruction asked for.
	const each = 1

	for _, kept := range station.Triggered() {
		if len(kept.Events) != each {
			t.Errorf("instruction %s keeps %+v", kept.MessageId, kept.Events)
		}
	}

	next := event("T13", nil)
	next.SeqNo = new(int32(polls))

	if station.MaySend(next) {
		t.Errorf("a fourth event may go: %+v", station.Triggered())
	}
}

// A Charging Station can send an event of each transaction for an instruction
// for every EVSE, and the CSMS does not know how many it has. The instructions
// keep the last events only, so that a Charging Station that is not accepted
// cannot make the CSMS keep more with each event. None is refused for it.
func TestChargingStation_Sent_keepsLastEvents(t *testing.T) {
	t.Parallel()

	const (
		limit, seqNo = 256, 1
		// sent is more than the events that the instructions keep.
		sent = 300
		// oldest and newest are the first and the last event.
		oldest, newest = 0, sent - 1
		// firstKept and lastKept are the transactions of the first and the
		// last event that the instruction still keeps, and last is the index of
		// the latter.
		firstKept, lastKept, last = "T44", "T299", limit - 1
	)

	messages := make([]chargingstation.Message, sent)
	for index := range messages {
		messages[index] = event("T"+strconv.Itoa(index), nil)
		messages[index].SeqNo = new(int32(seqNo))
	}

	station := sendsAll(t, askedForEvents(t, []*int32{nil}), messages)

	for _, kept := range station.Triggered() {
		if len(kept.Events) != limit ||
			kept.Events[oldest].TransactionId != firstKept ||
			kept.Events[last].TransactionId != lastKept {
			t.Errorf("kept %d events, want the last %d: %+v",
				len(kept.Events), limit, kept.Events)
		}
	}

	if !station.MaySend(messages[oldest]) ||
		!station.MaySend(messages[newest]) {
		t.Errorf("an event may not go again: %+v", station.Triggered())
	}
}

// When there are too many instructions, the oldest one that is over goes
// first. The Charging Station can still send the later event again.
func TestChargingStation_Trigger_fullKeepsLaterRepeat(t *testing.T) {
	t.Parallel()

	const (
		firstEvse, secondEvse, seqNo = 1, 2, 4
		event1, event2               = "T7", "T8"
		// beats is one more than fits next to the instructions of two events.
		beats = 63
	)

	one, two := new(int32(firstEvse)), new(int32(secondEvse))
	older, newer := event(event1, one), event(event2, two)
	older.SeqNo, newer.SeqNo = new(int32(seqNo)), new(int32(seqNo))

	station := sendsAll(t, askedForEvents(t, []*int32{one, two}),
		[]chargingstation.Message{older, newer})

	for call := range beats {
		station = accepted(t, station, told(
			"beat"+strconv.Itoa(call), ocpp21j.ActionHeartbeat, true,
		))
	}

	if station.MaySend(older) || !station.MaySend(newer) {
		t.Errorf("the repeats: %+v", station.Triggered())
	}
}

// A Charging Station that gets no answer to a TransactionEventRequest sends it
// again (E13.FR.02), with the same seqNo. The CSMS asked for that event, so it
// passes again (B02.FR.09). It is no second event.
func TestChargingStation_MaySend_repeatedEvent(t *testing.T) {
	t.Parallel()

	const (
		firstEvse, secondEvse, seqNo, nextSeqNo = 1, 2, 4, 5
		event1, event2                          = "T1", "T2"
	)

	one, two := new(int32(firstEvse)), new(int32(secondEvse))
	sent, next := event(event1, one), event(event1, nil)
	sent.SeqNo, next.SeqNo = new(int32(seqNo)), new(int32(nextSeqNo))

	station := sendsAll(t, askedForEvents(t, []*int32{one, two}),
		[]chargingstation.Message{sent, sent})

	const otherEvse = 3

	other := sent
	other.EvseId = new(int32(otherEvse))

	if station.MaySend(next) || station.MaySend(other) {
		t.Errorf("another event may go: %+v", station.Triggered())
	}

	station = sendsAll(t, station,
		[]chargingstation.Message{event(event2, two)})

	if station.MaySend(event(event2, two)) {
		t.Errorf("a second event may go: %+v", station.Triggered())
	}
}

// Only a TransactionEventRequest is a repeat. Another message with the
// transaction and the seqNo of an event needs a trigger of its own
// (B02.FR.09).
func TestChargingStation_MaySend_repeatWithOtherAction(t *testing.T) {
	t.Parallel()

	const firstEvse, seqNo = 1, 4

	one := new(int32(firstEvse))
	sent := event("T11", one)
	sent.SeqNo = new(int32(seqNo))

	station := sendsAll(t, askedForEvents(t, []*int32{one}),
		[]chargingstation.Message{sent})

	other := sent
	other.Action = ocpp21j.ActionHeartbeat

	if station.MaySend(other) {
		t.Errorf("a Heartbeat may go: %+v", station.Triggered())
	}
}

// A repeat that names an EVSE for the first time says something new about the
// transaction. It is no repeat, so that EVSE needs a trigger (B02.FR.09).
func TestChargingStation_MaySend_repeatNamesNewEVSE(t *testing.T) {
	t.Parallel()

	const firstEvse, secondEvse, otherEvse, seqNo = 1, 2, 3, 4

	one, two := new(int32(firstEvse)), new(int32(secondEvse))
	sent := event("T7", nil)
	sent.SeqNo = new(int32(seqNo))

	station := sendsAll(t, askedForEvents(t, []*int32{one, two}),
		[]chargingstation.Message{sent})

	other := sent
	other.EvseId = new(int32(otherEvse))

	if station.MaySend(other) {
		t.Errorf("EVSE 3 may send: %+v", station.Triggered())
	}

	if !station.MaySend(sent) {
		t.Errorf("the repeat may not go: %+v", station.Triggered())
	}
}

// A repeat that names another connector than the trigger is not the event that
// the CSMS asked for (B02.FR.09). The first event with that connector is
// refused, and so is the repeat.
func TestChargingStation_MaySend_repeatNamesOtherConnector(t *testing.T) {
	t.Parallel()

	const evse, connector, otherConnector, seqNo = 1, 1, 2, 4

	asked := event("", new(int32(evse)))
	asked.ConnectorId = new(int32(connector))

	sent := event("T12", new(int32(evse)))
	sent.ConnectorId, sent.SeqNo = new(int32(connector)), new(int32(seqNo))

	station := sendsAll(t, accepted(t, boot(t,
		chargingstation.New(ocpp21j.ChargingStationIdentity{}),
		types.RegistrationStatusEnumTypePending,
	), chargingstation.Instruction{
		Message: asked, MessageId: "connector", Once: true, Accepted: false,
		Done: nil, Events: nil, Connectors: nil,
	}), []chargingstation.Message{sent})

	other := sent
	other.ConnectorId = new(int32(otherConnector))

	if station.MaySend(other) {
		t.Errorf("connector 2 may send: %+v", station.Triggered())
	}

	if !station.MaySend(sent) {
		t.Errorf("the same event may not go: %+v", station.Triggered())
	}
}

// The repeat can come after other messages: events can arrive in another order
// than they occurred, because the Charging Station sends them again later
// (Part 2, E, section 1.3.2).
func TestChargingStation_MaySend_lateRepeat(t *testing.T) {
	t.Parallel()

	const (
		firstEvse, secondEvse, seqNo, nextSeqNo = 1, 2, 4, 5
		event1, event2, event3                  = "T4", "T5", "T6"
		beat                                    = ocpp21j.ActionHeartbeat
	)

	one, two := new(int32(firstEvse)), new(int32(secondEvse))
	sent, next := event(event1, one), event(event1, one)
	sent.SeqNo, next.SeqNo = new(int32(seqNo)), new(int32(nextSeqNo))

	station := accepted(t, askedForEvents(t, []*int32{one, two}),
		told(callId, beat, true))
	station = sendsAll(t, station, []chargingstation.Message{
		sent, about(beat, reportId), sent, event(event2, two), sent,
	})

	if station.MaySend(next) || station.MaySend(event(event3, one)) {
		t.Errorf("another event may go: %+v", station.Triggered())
	}
}

// The trigger that the last event completed stays for a repeat of that event.
// It asks for nothing more: the next event ends a trigger for every EVSE, as
// without it, so that trigger does not count in a later Pending (B02.FR.09).
func TestChargingStation_Sent_afterCompletedTrigger(t *testing.T) {
	t.Parallel()

	const (
		firstEvse, secondEvse, seqNo, nextSeqNo = 1, 2, 4, 5
		event1, event2                          = "T1", "T2"
	)

	one, two := new(int32(firstEvse)), new(int32(secondEvse))
	first, next := event(event1, one), event(event1, one)
	first.SeqNo, next.SeqNo = new(int32(seqNo)), new(int32(nextSeqNo))

	station := boot(t,
		chargingstation.New(ocpp21j.ChargingStationIdentity{}),
		types.RegistrationStatusEnumTypeAccepted,
	)
	station = asksForEvents(t, station, []*int32{one})
	station, _ = station.Sent(first)
	station = asksForEvents(t, station, []*int32{nil})
	station, _ = station.Sent(next)
	station = boot(t, station, types.RegistrationStatusEnumTypePending)

	if station.MaySend(event(event2, two)) {
		t.Errorf("EVSE 2 may send: %+v", station.Triggered())
	}
}

// The Charging Station keeps its own copy of the seqNo of an event.
func TestChargingStation_Sent_copiesSeqNo(t *testing.T) {
	t.Parallel()

	const firstEvse, seqNo, nextSeqNo = 1, 4, 5

	one := new(int32(firstEvse))
	sent := event("T9", one)
	sent.SeqNo = new(int32(seqNo))

	station := sendsAll(t, askedForEvents(t, []*int32{one}),
		[]chargingstation.Message{sent})

	*sent.SeqNo = nextSeqNo

	for _, kept := range station.Triggered() {
		for _, event := range kept.Events {
			*event.SeqNo = nextSeqNo
		}
	}

	if station.MaySend(sent) {
		t.Errorf("the next event may go: %+v", station.Triggered())
	}
}

// maySendEvents returns whether the Charging Station may send an event of each
// EVSE.
func maySendEvents(
	station chargingstation.ChargingStation,
	evses []*int32,
) []bool {
	allowed := make([]bool, len(evses))
	for index, evseId := range evses {
		allowed[index] = station.MaySend(event("T3", evseId))
	}

	return allowed
}

// askedForEvents returns a pending Charging Station that accepted one trigger
// for a TransactionEventRequest of each EVSE. Nil stands for every EVSE.
func askedForEvents(
	t *testing.T,
	evses []*int32,
) chargingstation.ChargingStation {
	t.Helper()

	return asksForEvents(t, boot(t,
		chargingstation.New(ocpp21j.ChargingStationIdentity{}),
		types.RegistrationStatusEnumTypePending,
	), evses)
}

// asksForEvents returns the Charging Station after it accepted the triggers of
// askedForEvents.
func asksForEvents(
	t *testing.T,
	station chargingstation.ChargingStation,
	evses []*int32,
) chargingstation.ChargingStation {
	t.Helper()

	for index, evseId := range evses {
		station = accepted(t, station, chargingstation.Instruction{
			Message:   event("", evseId),
			MessageId: strconv.Itoa(index),
			Once:      evseId != nil, Accepted: false,
			Done: nil, Events: nil, Connectors: nil,
		})
	}

	return station
}

// sendsAll returns the Charging Station after it sent the messages. Each of
// them must be allowed.
func sendsAll(
	t *testing.T,
	station chargingstation.ChargingStation,
	messages []chargingstation.Message,
) chargingstation.ChargingStation {
	t.Helper()

	for index, message := range messages {
		if !station.MaySend(message) {
			t.Fatalf("message %d may not go: %+v", index, station.Triggered())
		}

		station, _ = station.Sent(message)
	}

	return station
}

// event returns a TransactionEventRequest. It has no transactionId when
// transactionId is empty, as in an instruction.
func event(transactionId string, evseId *int32) chargingstation.Message {
	message := chargingstation.Message{
		Action: ocpp21j.ActionTransactionEvent, RequestId: nil,
		EvseId: evseId, ConnectorId: nil,
		CertificateType: "", TransactionId: nil, SeqNo: nil,
	}
	if transactionId != "" {
		message.TransactionId = &transactionId
	}

	return message
}

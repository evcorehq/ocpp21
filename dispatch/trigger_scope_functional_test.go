//go:build !unit && !integration

package dispatch_test

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/evcorehq/ocpp21/internal/testutil"
	"github.com/evcorehq/ocpp21j"
)

// The messages of one EVSE that a trigger can ask for.
const (
	meterOf = `{"evseId":%d,"meterValue":[{"timestamp":` +
		`"2026-12-25T10:00:00Z","sampledValue":[{"value":1}]}]}`
	eventOf = `{"eventType":"Updated","timestamp":"2026-12-25T10:00:00Z",` +
		`"triggerReason":"Trigger","seqNo":1,` +
		`"transactionInfo":{"transactionId":"t1"}%s}`
	firstEVSE, secondEVSE = 1, 2
	// eventTrigger asks for the TransactionEventRequest of each transaction.
	eventTrigger = `"TransactionEvent"`
)

// bootedStation returns a fixture whose station booted with the status.
func bootedStation(t *testing.T, status string) fixture {
	t.Helper()

	return newFixture(csms{}).boots(t, status)
}

// boots returns the fixture after the station booted with the status.
func (f fixture) boots(t *testing.T, status string) fixture {
	t.Helper()

	f = f.with(csms{
		ocpp21j.ActionBootNotification: booted(status),
		ocpp21j.ActionSignCertificate:  statusRejected,
		ocpp21j.ActionTransactionEvent: empty,
	})

	_, err := f.handle(t, ocpp21j.ActionBootNotification, bootRequest)
	testutil.NoError(t, err)

	return f
}

// trigger makes the station accept a trigger with the requestedMessage.
func (f fixture) trigger(t *testing.T, requestedMessage string) {
	t.Helper()

	f.sending(t, ocpp21j.ActionTriggerMessage,
		`{"requestedMessage":`+requestedMessage+`}`)
	f.answered(t, ocpp21j.ActionTriggerMessage, statusAccepted)
}

// A station that answered a trigger for every EVSE while it was accepted gets
// nothing from it after a reboot: nobody asked for the message since
// (B02.FR.09).
func TestDispatcher_trigger_answeredBeforeReboot(t *testing.T) {
	t.Parallel()

	const (
		polls = 3
		meter = ocpp21j.ActionMeterValues
	)

	fix := bootedStation(t, bootAccepted)

	for range polls {
		fix.trigger(t, `"MeterValues"`)
		fix.expect(t, meter, fmt.Sprintf(meterOf, firstEVSE), empty)
	}

	fix = fix.boots(t, bootPending)
	fix.expect(t, meter, fmt.Sprintf(meterOf, firstEVSE), securityError)
	fix.expect(t, meter, fmt.Sprintf(meterOf, secondEVSE), securityError)
}

// A TransactionEventRequest may leave out its evse (E01.FR.16). A trigger that
// was answered before the reboot does not let one in either.
func TestDispatcher_trigger_eventWithoutEVSE(t *testing.T) {
	t.Parallel()

	const event = ocpp21j.ActionTransactionEvent

	fix := bootedStation(t, bootAccepted)
	fix.trigger(t, eventTrigger)
	fix.expect(t, event, fmt.Sprintf(eventOf, `,"evse":{"id":1}`), empty)
	fix = fix.boots(t, bootPending)
	fix.expect(t, event, later(fmt.Sprintf(eventOf, "")), securityError)
}

// A TransactionEventRequest without evse still says which transaction it is
// about. So a pending station sends one for each transaction, and no more
// (B02.FR.09 and F06.FR.11).
func TestDispatcher_trigger_oneEventForEachTransaction(t *testing.T) {
	t.Parallel()

	const event = ocpp21j.ActionTransactionEvent

	first := fmt.Sprintf(eventOf, "")
	withEVSE := fmt.Sprintf(eventOf, `,"evse":{"id":1}`)
	second := strings.Replace(first, `"t1"`, `"t2"`, oneTime)

	fix := bootedStation(t, bootPending)
	fix.trigger(t, eventTrigger)
	fix.expect(t, event, first, empty)
	fix.expect(t, event, later(first), securityError)
	fix.expect(t, event, later(withEVSE), securityError)
	fix.expect(t, event, second, empty)
	fix.expect(t, event, later(second), securityError)
	// The case of a transactionId does not count.
	fix.expect(t, event,
		later(strings.Replace(first, `:"t1"`, `:"T1"`, oneTime)), securityError)

	// An empty transactionId is a valid one.
	noId := strings.Replace(second, `"t2"`, `""`, oneTime)
	fix.expect(t, event, noId, empty)
	fix.expect(t, event, later(noId), securityError)

	fix = bootedStation(t, bootPending)
	fix.trigger(t, eventTrigger)
	fix.expect(t, event, withEVSE, empty)
	fix.expect(t, event, later(first), securityError)
}

// A Charging Station sends a TransactionEventRequest again when it gets no
// answer in time (E13.FR.02). The CSMS asked for that event, so the repeat gets
// an answer too, and not SecurityError (B02.FR.09).
func TestDispatcher_trigger_repeatedEvent(t *testing.T) {
	t.Parallel()

	const event = ocpp21j.ActionTransactionEvent

	payload := fmt.Sprintf(eventOf, "")

	fix := bootedStation(t, bootPending)
	fix.trigger(t, `"TransactionEvent","evse":{"id":1}`)
	fix.expect(t, event, payload, empty)
	fix.expect(t, event, payload, empty)
	fix.expect(t, event, later(payload), securityError)
	// Another message with the fields of the event is no repeat.
	fix.expect(t, ocpp21j.ActionHeartbeat, payload, securityError)
}

// The repeat can come after other messages that the CSMS asked for: events can
// arrive in another order than they occurred, because the Charging Station
// sends them again later (Part 2, E, section 1.3.2).
func TestDispatcher_trigger_lateRepeat(t *testing.T) {
	t.Parallel()

	const (
		event = ocpp21j.ActionTransactionEvent
		meter = ocpp21j.ActionMeterValues
	)

	payload := fmt.Sprintf(eventOf, "")
	other := strings.Replace(
		fmt.Sprintf(eventOf, `,"evse":{"id":2}`), "t1", "t2", oneTime,
	)

	fix := bootedStation(t, bootPending)
	fix.trigger(t, `"TransactionEvent","evse":{"id":1}`)
	fix.expect(t, event, payload, empty)
	fix.trigger(t, `"MeterValues","evse":{"id":1}`)
	fix.expect(t, meter, fmt.Sprintf(meterOf, firstEVSE), empty)
	fix.expect(t, event, payload, empty)
	fix.trigger(t, `"TransactionEvent","evse":{"id":2}`)
	fix.expect(t, event, other, empty)
	fix.expect(t, event, payload, empty)
	fix.expect(t, event, later(payload), securityError)
}

// seqNoOf returns the seqNo that the engine reads in a payload.
func seqNoOf(payload string) string {
	var fields struct {
		SeqNo json.RawMessage `json:"seqNo"`
	}

	_ = json.Unmarshal([]byte(payload), &fields)

	return string(fields.SeqNo)
}

// later returns the payload of the next event of the same transaction.
func later(payload string) string {
	return strings.Replace(payload, `"seqNo":1`, `"seqNo":2`, oneTime)
}

// The CSMS asked for the message before the reboot, and the station sends it
// after: every EVSE may send once (B02.FR.09 and F06.FR.11). Do not end an
// accepted trigger when the status becomes Pending.
func TestDispatcher_trigger_notAnsweredBeforeReboot(t *testing.T) {
	t.Parallel()

	const meter = ocpp21j.ActionMeterValues

	fix := bootedStation(t, bootAccepted)
	fix.trigger(t, `"MeterValues"`)
	fix = fix.boots(t, bootPending)

	for _, evse := range []int{firstEVSE, secondEVSE} {
		fix.expect(t, meter, fmt.Sprintf(meterOf, evse), empty)
		fix.expect(t, meter, fmt.Sprintf(meterOf, evse), securityError)
	}
}

// A report that started before the reboot can end after it.
func TestDispatcher_trigger_reportOverReboot(t *testing.T) {
	t.Parallel()

	const report = ocpp21j.ActionNotifyReport

	fix := bootedStation(t, bootAccepted)
	fix.sending(t, ocpp21j.ActionGetBaseReport, baseReport)
	fix.answered(t, ocpp21j.ActionGetBaseReport, statusAccepted)
	fix.expect(t, report, reportPart, empty)
	fix = fix.boots(t, bootPending)
	fix.expect(t, report, reportEnd, empty)
	fix.expect(t, report, reportEnd, securityError)
}

// A custom trigger for a report lets any report in while the status is Pending,
// because it names none. It ends with the report that came while the station
// was accepted.
func TestDispatcher_trigger_customReportOverReboot(t *testing.T) {
	t.Parallel()

	const report = ocpp21j.ActionNotifyReport

	fix := bootedStation(t, bootAccepted)
	fix.trigger(t, `"CustomTrigger","customTrigger":"NotifyReport"`)
	fix.expect(t, report, reportEnd, empty)
	fix = fix.boots(t, bootPending)
	fix.expect(t, report, reportEnd, securityError)
}

// A custom trigger for StatusNotification asks for each connector, because the
// message is about a connector and not about an EVSE (F06.FR.18).
func TestDispatcher_trigger_customStatus(t *testing.T) {
	t.Parallel()

	const status = ocpp21j.ActionStatusNotification

	second := strings.Replace(
		statusRequest, `"connectorId":1`, `"connectorId":2`, oneTime,
	)

	fix := bootedStation(t, bootPending)
	fix.trigger(t, `"CustomTrigger","customTrigger":"StatusNotification"`)
	fix.expect(t, status, statusRequest, empty)
	fix.expect(t, status, second, empty)
	fix.expect(t, status, statusRequest, securityError)
	fix.expect(t, status, second, securityError)
}

// The same for the connectors of one EVSE.
func TestDispatcher_trigger_customStatusOfEVSE(t *testing.T) {
	t.Parallel()

	const status = ocpp21j.ActionStatusNotification

	part := func(old, other string) string {
		return strings.Replace(statusRequest, old, other, oneTime)
	}

	fix := bootedStation(t, bootPending)
	fix.trigger(t, `"CustomTrigger","customTrigger":"StatusNotification",`+
		`"evse":{"id":1}`)
	fix.expect(t, status, statusRequest, empty)
	fix.expect(t, status, statusRequest, securityError)
	fix.expect(t, status, part(`"evseId":1`, `"evseId":2`), securityError)
	fix.expect(t, status, part(`"connectorId":1`, `"connectorId":2`), empty)
}

// A trigger for one certificate asks for that one only: "the certificate for
// which the update was triggered" (A02.FR.13). Any other one is a message that
// the CSMS did not trigger (B02.FR.09). A request without a certificateType
// fits each trigger, and a combined certificate serves every purpose.
func TestDispatcher_trigger_certificateType(t *testing.T) {
	t.Parallel()

	const (
		station    = `,"certificateType":"ChargingStationCertificate"`
		v2g        = `,"certificateType":"V2GCertificate"`
		v2g20      = `,"certificateType":"V2G20Certificate"`
		forStation = "SignChargingStationCertificate"
		forV2G     = "SignV2GCertificate"
		combined   = "SignCombinedCertificate"
		sign       = ocpp21j.ActionSignCertificate
	)

	for _, test := range []struct{ trigger, certificate, want string }{
		{forStation, station, statusRejected},
		{forStation, "", statusRejected},
		{forStation, v2g, securityError},
		{forV2G, v2g, statusRejected},
		{forV2G, "", statusRejected},
		{forV2G, station, securityError},
		{combined, "", statusRejected},
		{combined, station, statusRejected},
		{combined, v2g, statusRejected},
		{"SignV2G20Certificate", v2g20, statusRejected},
		{"SignV2G20Certificate", v2g, securityError},
		{forV2G, v2g20, securityError},
	} {
		t.Run(test.trigger+test.certificate, func(t *testing.T) {
			t.Parallel()

			request := `{"csr":"x"` + test.certificate + `}`

			fix := bootedStation(t, bootPending)
			fix.expect(t, sign, request, securityError)
			fix.trigger(t, `"`+test.trigger+`"`)
			fix.expect(t, sign, request, test.want)
			// The station may send it again (A02.FR.17).
			fix.expect(t, sign, request, test.want)
		})
	}
}

// A trigger never lets a pending station send two events of a transaction,
// whatever the transactionInfo holds (F06.FR.11).
func FuzzDispatcher_Handle_transactionInfo(f *testing.F) {
	f.Add(`{"transactionId":"t1"}`)
	f.Add(`{"transactionId":"T1","chargingState":"Charging"}`)
	f.Add(`{"transactionId":""}`)
	f.Add(`{"transactionId":1}`)
	f.Add(`{}`)
	f.Add(`[]`)
	f.Add(`null`)
	// A second seqNo wins over the first one, also with an escaped name.
	f.Add(`{"transactionId":"t1"},"seqNo":3`)
	f.Add(`{"transactionId":"t1"},"seq\u004eo":1`)

	f.Fuzz(func(t *testing.T, info string) {
		const event = ocpp21j.ActionTransactionEvent

		payload := strings.Replace(fmt.Sprintf(eventOf, ""),
			`{"transactionId":"t1"}`, info, oneTime)

		_, err := ocpp21j.NewCall(messageId(t), event, json.RawMessage(payload))
		if err != nil {
			t.Skip("not an OCPP-J payload")
		}

		// A second seqNo in the payload would win over the one that later
		// changes.
		if seqNoOf(payload) == seqNoOf(later(payload)) {
			t.Skip("changes the seqNo")
		}

		fix := bootedStation(t, bootPending)
		fix.trigger(t, eventTrigger)
		// The first event may break a rule. Only the second one counts.
		_, _ = fix.handle(t, event, payload)

		answer, err := fix.handle(t, event, later(payload))
		if err == nil && answer == empty {
			t.Errorf("the station sent %s twice", payload)
		}
	})
}

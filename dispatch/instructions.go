package dispatch

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/evcorehq/ocpp21/chargingstation"
	"github.com/evcorehq/ocpp21j"
	"github.com/evcorehq/ocpp21messages/getbasereport"
	"github.com/evcorehq/ocpp21messages/getreport"
	"github.com/evcorehq/ocpp21messages/notifyreport"
	"github.com/evcorehq/ocpp21messages/triggermessage"
	types "github.com/evcorehq/ocpp21types"
)

// accepted is the status of the answer to a TriggerMessage, a GetBaseReport or
// a GetReport of a Charging Station that will send the message.
const accepted = "Accepted"

// noReport is the requestId of an instruction for no report.
const noReport = 0

// Answered notes the answer of the Charging Station to a CALL of the CSMS.
// While the registration status is Pending, the station may send the message
// that a TriggerMessage, a GetBaseReport or a GetReport asked for only after it
// accepted that CALL (B02.FR.09): it "SHALL first send the TriggerMessage
// response, before sending the requested message" (F06.FR.04).
//
// action is the Action of the CALL. It is empty for an answer that came after
// the CALL timed out, when the caller does not know the CALL any more: the
// message ID of the answer names it. An answer to any other CALL changes
// nothing.
//
// Call it while no other message of the same Charging Station is handled.
func (d *Dispatcher) Answered(
	ctx context.Context,
	identity ocpp21j.ChargingStationIdentity,
	action ocpp21j.Action,
	answer ocpp21j.Message,
) error {
	if action != "" && !instructs(action) {
		return nil
	}

	station, err := d.station(ctx, identity)
	if err != nil {
		return err
	}

	note := station.Refuse
	if isAccepted(answer) {
		note = station.Accept
	}

	station, changed := note(answer.MessageId().String())
	if !changed {
		return nil
	}

	err = d.store.SaveChargingStation(ctx, station)
	if err != nil {
		return fmt.Errorf("dispatch: save: %w", err)
	}

	return nil
}

// completed ends the instruction that the message of the Charging Station
// completes. The handler has saved the station before, so it loads it again.
func (d *Dispatcher) completed(
	ctx context.Context,
	before chargingstation.ChargingStation,
	call ocpp21j.Call,
) error {
	if before.RegistrationStatus() != types.RegistrationStatusEnumTypePending {
		return nil
	}

	requestId, ends := endsReport(call)
	if !ends {
		return nil
	}

	station, err := d.station(ctx, before.Identity())
	if err != nil {
		return err
	}

	station, changed := station.Sent(call.Action(), requestId)
	if !changed {
		return nil
	}

	err = d.store.SaveChargingStation(ctx, station)
	if err != nil {
		return fmt.Errorf("dispatch: save: %w", err)
	}

	return nil
}

// endsReport returns the requestId of a NotifyReportRequest, and false when
// more parts of its report follow. For any other message it returns true.
func endsReport(call ocpp21j.Call) (int32, bool) {
	if call.Action() != ocpp21j.ActionNotifyReport {
		return noReport, true
	}

	report, err := ocpp21j.DecodeRequest[notifyreport.Request](call.Payload())
	if err != nil {
		return noReport, false
	}

	more := report.Tbc()

	return report.RequestId().Value(), more == nil || !*more
}

// instructs reports whether a CALL with the Action can ask the Charging Station
// for a message (B02.FR.02).
func instructs(action ocpp21j.Action) bool {
	return action == ocpp21j.ActionTriggerMessage ||
		action == ocpp21j.ActionGetBaseReport ||
		action == ocpp21j.ActionGetReport
}

// isAccepted reports whether answer is a CALLRESULT with status Accepted.
func isAccepted(answer ocpp21j.Message) bool {
	result, ok := answer.(ocpp21j.CallResult)
	if !ok {
		return false
	}

	var response struct {
		Status string `json:"status"`
	}

	err := json.Unmarshal(result.Payload(), &response)

	return err == nil && response.Status == accepted
}

// askedFor returns the instruction in a CALL, and false when the CALL asks for
// no message.
func askedFor(call ocpp21j.Call) (chargingstation.Instruction, bool) {
	instruction := chargingstation.Instruction{
		MessageId: call.MessageId().String(),
		Action:    ocpp21j.ActionNotifyReport,
		RequestId: noReport,
		Once:      false,
		Accepted:  false,
	}

	//nolint:exhaustive // Every other Action asks for no message.
	switch call.Action() {
	case ocpp21j.ActionGetBaseReport:
		request, err := ocpp21j.DecodeRequest[getbasereport.Request](
			call.Payload(),
		)
		instruction.RequestId = request.RequestId().Value()

		return instruction, err == nil
	case ocpp21j.ActionGetReport:
		request, err := ocpp21j.DecodeRequest[getreport.Request](call.Payload())
		instruction.RequestId = request.RequestId().Value()

		return instruction, err == nil
	case ocpp21j.ActionTriggerMessage:
		request, err := ocpp21j.DecodeRequest[triggermessage.Request](
			call.Payload(),
		)
		instruction.Action, instruction.Once = requested(request)

		return instruction, err == nil && instruction.Action.IsValid()
	default:
		return instruction, false
	}
}

// requested returns the Action of the message that the request asks for, and
// whether it asks for one message. The four certificate triggers ask for a
// SignCertificateRequest, which the Charging Station may repeat (A02.FR.17). A
// custom trigger can be the name of a message (F06.FR.18).
// Every other value of requestedMessage is the name of its Action.
func requested(request triggermessage.Request) (ocpp21j.Action, bool) {
	message := request.RequestedMessage()

	//nolint:exhaustive // Every other value is an Action.
	switch message {
	case types.MessageTriggerEnumTypeSignChargingStationCertificate,
		types.MessageTriggerEnumTypeSignV2GCertificate,
		types.MessageTriggerEnumTypeSignV2G20Certificate,
		types.MessageTriggerEnumTypeSignCombinedCertificate:
		return ocpp21j.ActionSignCertificate, false
	case types.MessageTriggerEnumTypeCustomTrigger:
		custom := request.CustomTrigger()
		if custom == nil {
			return "", false
		}

		return ocpp21j.Action(custom.Value()), false
	case types.MessageTriggerEnumTypeMeterValues,
		types.MessageTriggerEnumTypeTransactionEvent,
		types.MessageTriggerEnumTypeStatusNotification:
		// Without an evse, the request is for every one (F06.FR.11).
		return ocpp21j.Action(message), request.Evse() != nil
	default:
		return ocpp21j.Action(message), true
	}
}

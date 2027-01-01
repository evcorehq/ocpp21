package dispatch

import (
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/evcorehq/ocpp21/chargingstation"
	"github.com/evcorehq/ocpp21j"
	"github.com/evcorehq/ocpp21messages/getbasereport"
	"github.com/evcorehq/ocpp21messages/getreport"
	"github.com/evcorehq/ocpp21messages/triggermessage"
	types "github.com/evcorehq/ocpp21types"
)

// Answered notes the answer of the Charging Station to a CALL of the CSMS.
// While the registration status is Pending, the station may send the message
// that a TriggerMessage, a GetBaseReport or a GetReport asked for only after it
// accepted that CALL (B02.FR.09): it "SHALL first send the TriggerMessage
// response, before sending the requested message" (F06.FR.04).
//
// action is the Action of the CALL, signed or not. It is empty for an answer
// that came after the CALL timed out, when the caller does not know the CALL
// any more: the message ID of the answer names it. An answer to any other CALL
// changes nothing.
//
// Call it while no other message of the same Charging Station is handled.
func (d *Dispatcher) Answered(
	ctx context.Context,
	identity ocpp21j.ChargingStationIdentity,
	action ocpp21j.Action,
	answer ocpp21j.Message,
) error {
	if action != "" && !instructs(unsigned(action)) {
		return nil
	}

	station, err := d.station(ctx, identity)
	if err != nil {
		return err
	}

	if isAccepted(answer) {
		return d.saveChanged(ctx)(
			station.Accept(answer.MessageId().String()),
		)
	}

	return d.saveChanged(ctx)(station.Refuse(answer.MessageId().String()))
}

// Discard ends the instruction of a CALL that never went out. No answer can
// belong to such a CALL, so none may let the Charging Station send a message
// (B02.FR.09). For any other CALL, and for one that the Charging Station
// answered, it changes nothing.
//
// Call it while no message of the same Charging Station is handled, and never
// for a CALL that went out: its answer can still come.
func (d *Dispatcher) Discard(
	ctx context.Context,
	identity ocpp21j.ChargingStationIdentity,
	messageId string,
) error {
	station, err := d.station(ctx, identity)
	if err != nil {
		return err
	}

	return d.saveChanged(ctx)(station.Refuse(messageId))
}

// saveChanged returns the function that saves a Charging Station that changed.
func (d *Dispatcher) saveChanged(
	ctx context.Context,
) func(chargingstation.ChargingStation, bool) error {
	return func(station chargingstation.ChargingStation, changed bool) error {
		if !changed {
			return nil
		}

		err := d.store.SaveChargingStation(ctx, station)
		if err != nil {
			return fmt.Errorf("dispatch: save: %w", err)
		}

		return nil
	}
}

// run calls the handler of a CALL. A CALL that completes an instruction ends it
// first: when the store cannot save that, nothing is handled, so the Charging
// Station can send the message again without a second record of it. After the
// handler, a fault of the store could let the Charging Station send the message
// of one trigger twice (B02.FR.09). When the handler refuses the message or
// fails, the instruction opens again. When the store cannot save that either,
// it stays closed, and the CSMS has to ask again: it never lets in a message
// that it did not ask for.
func (d *Dispatcher) run(
	ctx context.Context,
	handle handler,
	station chargingstation.ChargingStation,
	call ocpp21j.Call,
) (json.RawMessage, error) {
	ask := func(station chargingstation.ChargingStation) (
		json.RawMessage, error,
	) {
		payload, err := handle(ctx, d, station, call.Payload())
		if err != nil {
			err = fmt.Errorf(wrapAction, call.Action(), err)
		}

		return payload, err
	}

	ended, completes := completed(station, call)
	if !completes {
		return ask(station)
	}

	err := d.saveChanged(ctx)(ended, true)
	if err != nil {
		return nil, err
	}

	payload, fault := ask(ended)
	if payload != nil {
		return payload, fault
	}

	err = d.reopen(ctx, station)
	if err != nil {
		return nil, err
	}

	return nil, fault
}

// reopenTimeout is how long the Dispatcher waits for the store to open an
// instruction again.
const reopenTimeout = 5 * time.Second

// reopen saves the station with its instruction again. It does so also when
// ctx is over, which can be why the handler failed.
func (d *Dispatcher) reopen(
	ctx context.Context,
	station chargingstation.ChargingStation,
) error {
	ctx, cancel := context.WithTimeout(
		context.WithoutCancel(ctx), reopenTimeout,
	)
	defer cancel()

	return d.saveChanged(ctx)(station, true)
}

// completed returns the station without the instruction that its message
// completes, and false when it completes none.
func completed(
	station chargingstation.ChargingStation,
	call ocpp21j.Call,
) (chargingstation.ChargingStation, bool) {
	message, last := messageOf(call)
	if !last {
		return station, false
	}

	return station.Sent(message)
}

// messageOf returns what a CALL of the Charging Station is about, and false
// when it is a NotifyReportRequest and more parts of its report follow. It
// leaves out what it cannot read: the handler refuses a payload that breaks a
// rule.
func messageOf(call ocpp21j.Call) (chargingstation.Message, bool) {
	type evse struct {
		Id          *int32 `json:"id"`
		ConnectorId *int32 `json:"connectorId"`
	}

	var fields struct {
		RequestId   *int32 `json:"requestId"`
		EvseId      *int32 `json:"evseId"`
		ConnectorId *int32 `json:"connectorId"`
		Evse        evse   `json:"evse"`
		Tbc         bool   `json:"tbc"`
	}

	_ = json.Unmarshal(call.Payload(), &fields)

	return chargingstation.Message{
		Action:      call.Action(),
		RequestId:   fields.RequestId,
		EvseId:      cmp.Or(fields.EvseId, fields.Evse.Id),
		ConnectorId: cmp.Or(fields.ConnectorId, fields.Evse.ConnectorId),
	}, !fields.Tbc
}

// instructs reports whether a CALL with the Action can ask the Charging Station
// for a message (B02.FR.02).
func instructs(action ocpp21j.Action) bool {
	return action == ocpp21j.ActionTriggerMessage ||
		action == ocpp21j.ActionGetBaseReport ||
		action == ocpp21j.ActionGetReport
}

// isAccepted reports whether answer is a valid CALLRESULT with status Accepted.
// An answer that breaks the schema accepts nothing.
//
// The responses to a TriggerMessage, a GetBaseReport and a GetReport have the
// same fields, and the same status Accepted. So it reads each of them as a
// TriggerMessageResponse, also when nobody knows the Action any more.
func isAccepted(answer ocpp21j.Message) bool {
	result, ok := answer.(ocpp21j.CallResult)
	if !ok {
		return false
	}

	response, err := ocpp21j.DecodeResponse[triggermessage.Response](
		result.Payload(),
	)

	return err == nil &&
		response.Status() == types.TriggerMessageStatusEnumTypeAccepted
}

// askedFor returns the instruction in a CALL, and false when the CALL asks for
// no message.
func askedFor(call ocpp21j.Call) (chargingstation.Instruction, bool) {
	instruction := chargingstation.Instruction{
		MessageId: call.MessageId().String(),
		Message:   everyMessage(ocpp21j.ActionNotifyReport),
		Once:      false,
		Accepted:  false,
		Done:      nil,
	}

	//nolint:exhaustive // Every other Action asks for no message.
	switch call.Action() {
	case ocpp21j.ActionGetBaseReport:
		request, err := ocpp21j.DecodeRequest[getbasereport.Request](
			call.Payload(),
		)
		instruction.RequestId = new(request.RequestId().Value())

		return instruction, err == nil
	case ocpp21j.ActionGetReport:
		request, err := ocpp21j.DecodeRequest[getreport.Request](call.Payload())
		instruction.RequestId = new(request.RequestId().Value())

		return instruction, err == nil
	case ocpp21j.ActionTriggerMessage:
		request, err := ocpp21j.DecodeRequest[triggermessage.Request](
			call.Payload(),
		)
		instruction.Message, instruction.Once = requested(request)

		return instruction, err == nil && instruction.Action.IsValid()
	default:
		return instruction, false
	}
}

// requested returns the message that the request asks for, and whether it asks
// for one message. The four certificate triggers ask for a
// SignCertificateRequest. A custom trigger can be the name of a message
// (F06.FR.18). Every other value of requestedMessage is the name of its Action.
func requested(request triggermessage.Request) (
	chargingstation.Message, bool,
) {
	action := ocpp21j.Action(request.RequestedMessage())

	//nolint:exhaustive // Every other value is an Action.
	switch request.RequestedMessage() {
	case types.MessageTriggerEnumTypeSignChargingStationCertificate,
		types.MessageTriggerEnumTypeSignV2GCertificate,
		types.MessageTriggerEnumTypeSignV2G20Certificate,
		types.MessageTriggerEnumTypeSignCombinedCertificate:
		action = ocpp21j.ActionSignCertificate
	case types.MessageTriggerEnumTypeCustomTrigger:
		if custom := request.CustomTrigger(); custom != nil {
			action = ocpp21j.Action(custom.Value())
		}
	default:
	}

	//nolint:exhaustive // Every other message is sent once.
	switch action {
	case ocpp21j.ActionSignCertificate, ocpp21j.ActionNotifyReport:
		// The station may repeat a SignCertificateRequest (A02.FR.17), and a
		// report has many parts.
		return everyMessage(action), false
	case ocpp21j.ActionMeterValues, ocpp21j.ActionTransactionEvent,
		ocpp21j.ActionStatusNotification:
		// Without an evse, the request is for every one (F06.FR.11).
		return about(action, request.Evse())
	default:
		return everyMessage(action), true
	}
}

// everyMessage returns the messages with the Action, for every EVSE and report.
func everyMessage(action ocpp21j.Action) chargingstation.Message {
	return chargingstation.Message{
		Action: action, RequestId: nil, EvseId: nil, ConnectorId: nil,
	}
}

// about returns the messages with the Action for evse, or for every one when it
// is nil, and whether that is one message.
func about(
	action ocpp21j.Action,
	evse *types.EVSEType,
) (chargingstation.Message, bool) {
	message := everyMessage(action)
	if evse == nil {
		return message, false
	}

	message.EvseId = new(evse.Id().Value())

	if connectorId := evse.ConnectorId(); connectorId != nil {
		message.ConnectorId = new(connectorId.Value())
	}

	return message, true
}

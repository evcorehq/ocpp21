package chargingstation

import (
	"slices"

	"github.com/evcorehq/ocpp21j"
	types "github.com/evcorehq/ocpp21types"
)

const (
	// maxInstructions bounds the instructions that a ChargingStation keeps. The
	// CSMS has one CALL in flight, so only instructions that got no
	// answer add up.
	maxInstructions = 64
	// one is the length of one instruction in a slice, and noIndex what
	// slices.IndexFunc returns when it finds none.
	one     = 1
	noIndex = -1
)

// Instruction is a message that the CSMS told the Charging Station to send
// while its registration status is Pending (B02.FR.02). A ChargingStation
// keeps it from the CALL of the CSMS until the Charging Station sent the
// message. A store can keep it as JSON.
type Instruction struct {
	// MessageId is the message ID of the CALL that asks for the message.
	MessageId string `json:"messageId"`
	// Action is the Action of the message.
	Action ocpp21j.Action `json:"action"`
	// RequestId is the requestId of the report, for a NotifyReportRequest.
	RequestId int32 `json:"requestId"`
	// Once is true when the CALL asks for one message, such as a Heartbeat.
	// It is false when it can ask for more, such as the MeterValues of every
	// EVSE.
	Once bool `json:"once"`
	// Accepted is true once the Charging Station answered that it will send the
	// message.
	Accepted bool `json:"accepted"`
}

// Trigger returns the Charging Station after the CSMS told it to send a
// message. It matters only while the registration status is Pending; otherwise
// Trigger returns c unchanged. The Charging Station may send the message once
// it accepted the instruction: see [ChargingStation.Accept].
func (c ChargingStation) Trigger(instruction Instruction) ChargingStation {
	if c.registration != types.RegistrationStatusEnumTypePending {
		return c
	}

	kept := append(slices.Clone(c.triggered), instruction)
	c.triggered = kept[max(len(kept), maxInstructions)-maxInstructions:]

	return c
}

// Triggered returns the instructions that the Charging Station has not
// completed, in the order of [ChargingStation.Trigger].
func (c ChargingStation) Triggered() []Instruction {
	return slices.Clone(c.triggered)
}

// Accept returns the Charging Station after it accepted the CALL with the
// message ID, and whether that changed it. It may send the message of the
// instruction from now on.
func (c ChargingStation) Accept(messageId string) (ChargingStation, bool) {
	index := slices.IndexFunc(c.triggered, awaits(messageId))
	if index == noIndex {
		return c, false
	}

	c.triggered = slices.Clone(c.triggered)
	c.triggered[index].Accepted = true

	return c, true
}

// Refuse returns the Charging Station after it did not accept the CALL with the
// message ID, and whether that changed it. The instruction is over.
func (c ChargingStation) Refuse(messageId string) (ChargingStation, bool) {
	return c.without(awaits(messageId))
}

// Sent returns the Charging Station after it sent the message with the Action,
// and whether that changed it. It ends the oldest instruction for one such
// message that the Charging Station accepted. For the last NotifyReportRequest
// of a report, requestId names the report. For any other message it is not
// used.
func (c ChargingStation) Sent(
	action ocpp21j.Action,
	requestId int32,
) (ChargingStation, bool) {
	return c.without(func(kept Instruction) bool {
		ends := kept.Once || action == ocpp21j.ActionNotifyReport &&
			kept.RequestId == requestId

		return kept.Accepted && kept.Action == action && ends
	})
}

// without returns c without the oldest instruction that matches, and whether
// there was one.
func (c ChargingStation) without(
	matches func(Instruction) bool,
) (ChargingStation, bool) {
	index := slices.IndexFunc(c.triggered, matches)
	if index == noIndex {
		return c, false
	}

	c.triggered = slices.Delete(
		slices.Clone(c.triggered), index, index+one,
	)

	return c, true
}

// awaits returns a test for the instruction of the CALL with the message ID
// that has no answer yet.
func awaits(messageId string) func(Instruction) bool {
	return func(kept Instruction) bool {
		return kept.MessageId == messageId && !kept.Accepted
	}
}

// instructed reports whether the Charging Station accepted an instruction to
// send a message with the Action.
func (c ChargingStation) instructed(action ocpp21j.Action) bool {
	return slices.ContainsFunc(c.triggered, func(kept Instruction) bool {
		return kept.Accepted && kept.Action == action
	})
}

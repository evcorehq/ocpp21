package chargingstation

import (
	"slices"

	"github.com/evcorehq/ocpp21j"
	types "github.com/evcorehq/ocpp21types"
)

const (
	// maxInstructions bounds the instructions that a ChargingStation keeps. The
	// CSMS has one CALL in flight, so only instructions that got no answer add
	// up, and those that stay for a repeat: see [ChargingStation.Sent].
	maxInstructions = 64
	// maxEvents bounds the events that the instructions keep that are not over.
	// An instruction for every EVSE keeps one of each transaction, and the CSMS
	// does not know how many transactions a Charging Station has. Each event
	// is stored, and compared for each message.
	maxEvents = 256
	// first is the index of the oldest instruction, one the length of one
	// instruction in a slice, and noIndex what slices.IndexFunc returns when it
	// finds none.
	first   = 0
	one     = 1
	noIndex = -1
)

// Message is what decides whether a pending Charging Station may send a
// message. A field is nil when the message does not name it. In an
// [Instruction], nil stands for every value.
type Message struct {
	// Action is the Action of the message.
	Action ocpp21j.Action `json:"action"`
	// RequestId is the requestId of a NotifyReportRequest.
	RequestId *int32 `json:"requestId,omitempty"`
	// EvseId is the EVSE that the message is about.
	EvseId *int32 `json:"evseId,omitempty"`
	// ConnectorId is the connector of that EVSE.
	ConnectorId *int32 `json:"connectorId,omitempty"`
	// CertificateType is the certificateType of a SignCertificateRequest. It is
	// empty when the message does not name it.
	CertificateType certificateType `json:"certificateType,omitempty"`
	// TransactionId is the transactionId of a TransactionEventRequest. It is
	// nil when the message has none.
	TransactionId *string `json:"transactionId,omitempty"`
	// SeqNo is the seqNo of a TransactionEventRequest. It is nil when the
	// message has none.
	SeqNo *int32 `json:"seqNo,omitempty"`
}

// isEvent reports whether m is a TransactionEventRequest of a transaction.
func (m Message) isEvent() bool {
	return m.Action == ocpp21j.ActionTransactionEvent && m.TransactionId != nil
}

// certificateType is the purpose of a certificate.
type certificateType = types.CertificateSigningUseEnumType

// covers reports whether an instruction for m lets the Charging Station send
// the other message.
func (m Message) covers(other Message) bool {
	return m.Action == other.Action &&
		fits(m.RequestId, other.RequestId) &&
		fits(m.EvseId, other.EvseId) &&
		fits(m.ConnectorId, other.ConnectorId) &&
		(m.CertificateType == "" || other.CertificateType == "" ||
			m.CertificateType == other.CertificateType)
}

// fits reports whether the value of a message is the one that the instruction
// names. A message that names none, such as a TransactionEventRequest without
// an evse, fits too.
func fits(asked, got *int32) bool {
	return asked == nil || got == nil || *asked == *got
}

// Instruction is a message that the CSMS told the Charging Station to send
// before or while its registration status is Pending (B02.FR.02). A
// ChargingStation keeps it from the CALL of the CSMS until the Charging Station
// sent the message, and one for a TransactionEventRequest longer: see
// [ChargingStation.Sent]. A store can keep it as JSON.
type Instruction struct {
	// Message is the message that the CALL asks for.
	Message

	// MessageId is the message ID of the CALL that asks for the message.
	MessageId string `json:"messageId"`
	// Once is true when the CALL asks for one message, such as a Heartbeat.
	// It is false when it can ask for more, such as the MeterValues of every
	// EVSE.
	Once bool `json:"once"`
	// Accepted is true once the Charging Station answered that it will send the
	// message.
	Accepted bool `json:"accepted"`
	// Done holds the EVSEs whose message came, when the CALL asks for one
	// message of every EVSE. A message that names no EVSE is not in it.
	Done []int32 `json:"done,omitempty"`
	// Events holds the TransactionEventRequests that the CALL may have asked
	// for. Such a message can leave out its EVSE (E01.FR.16), so more than one
	// instruction can hold it. The instructions that are not over hold the
	// last 256 events only.
	Events []Event `json:"events,omitempty"`
	// Connectors holds the connectors whose StatusNotification came. That
	// message is about a connector, so its EVSE is not in Done.
	Connectors []Connector `json:"connectors,omitempty"`
}

// Connector is a connector of an EVSE.
type Connector struct {
	// EvseId is the EVSE.
	EvseId int32 `json:"evseId"`
	// ConnectorId is the connector of that EVSE.
	ConnectorId int32 `json:"connectorId"`
}

// clone returns a copy that shares no value with i.
func (i Instruction) clone() Instruction {
	i.RequestId = cloned(i.RequestId)
	i.EvseId = cloned(i.EvseId)
	i.ConnectorId = cloned(i.ConnectorId)
	i.TransactionId = cloned(i.TransactionId)
	i.SeqNo = cloned(i.SeqNo)
	i.Done = slices.Clone(i.Done)
	i.Events = slices.Clone(i.Events)

	for index, event := range i.Events {
		i.Events[index].EvseId = cloned(event.EvseId)
		i.Events[index].SeqNo = cloned(event.SeqNo)
	}

	i.Connectors = slices.Clone(i.Connectors)

	return i
}

// Trigger returns the Charging Station after the CSMS told it to send a
// message. The registration status can still become Pending while the CALL is
// under way, so an instruction counts in every status but Rejected, in which
// Trigger returns c unchanged. The Charging Station may send the message once
// it accepted the instruction: see [ChargingStation.Accept]. An instruction
// that got no answer ends when another CALL has its message ID, for example on
// a new connection.
func (c ChargingStation) Trigger(instruction Instruction) ChargingStation {
	if c.registration == types.RegistrationStatusEnumTypeRejected {
		return c
	}

	kept := slices.DeleteFunc(
		slices.Clone(c.triggered), awaits(instruction.MessageId),
	)
	if len(kept) >= maxInstructions {
		kept = withoutOldest(kept)
	}

	kept = append(kept, instruction.clone())
	c.triggered = kept

	return c
}

// withoutOldest makes room for an instruction. The oldest one that is over
// goes first, then one that got no answer. What the Charging Station accepted
// and did not send yet goes last.
func withoutOldest(kept []Instruction) []Instruction {
	settled := settle(kept)

	over := settled.over()
	if len(over) > first {
		return slices.Concat(over[one:], settled.open())
	}

	oldest := max(slices.IndexFunc(kept, isUnanswered), first)

	return withoutIndex(kept, oldest)
}

// cloned returns a pointer to a copy of the value, or nil when there is none.
func cloned[T any](value *T) *T {
	if value == nil {
		return nil
	}

	return new(*value)
}

// isUnanswered reports whether an instruction has no answer yet.
func isUnanswered(kept Instruction) bool {
	return !kept.Accepted
}

// Triggered returns the instructions that the Charging Station has not
// completed, in the order of [ChargingStation.Trigger]. The list also has the
// ones that a TransactionEventRequest completed, in no fixed place. Those stay
// for a repeat of that event: see [ChargingStation.Sent].
func (c ChargingStation) Triggered() []Instruction {
	triggered := slices.Clone(c.triggered)
	for index, instruction := range triggered {
		triggered[index] = instruction.clone()
	}

	return triggered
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

// Sent returns the Charging Station after it sent the message, and whether that
// changed it. It ends the oldest instruction for one such message that the
// Charging Station accepted. Call it for a NotifyReportRequest only with the
// last part of the report. An instruction without a RequestId stands for every
// report, so it stays.
//
// An instruction for every EVSE lets each of them send one message, and each
// connector one StatusNotificationRequest, also when the status becomes Pending
// after the first one. An accepted Charging Station needs no instruction to
// send, so its first message ends the instruction. It then does not count in a
// later Pending (B02.FR.09). Before the first boot, only a message that names
// no EVSE does so.
//
// A TransactionEventRequest names its EVSE only once (E01.FR.16). One that
// names none can count for the instruction of any EVSE: see
// [Instruction.Events]. The Charging Station sends the request again when it
// gets no answer (E13.FR.02), also after other messages (Part 2, E, section
// 1.3.2). A repeat has the transaction and the seqNo of an event that an
// instruction asked for. It changes nothing, and [ChargingStation.MaySend]
// allows it. So an instruction that an event completed stays with that event.
// It ends with the others when a BootNotificationRequest gets another status
// than Pending, and before them when there are too many.
//
// The other instructions keep the last 256 events. An older one counts as not
// sent, so no event is refused for that limit.
func (c ChargingStation) Sent(message Message) (ChargingStation, bool) {
	if c.isRepeated(message) {
		return c, false
	}

	// An instruction that is over is for a TransactionEventRequest.
	if !message.isEvent() {
		return c.complete(message)
	}

	index := c.open().everyEVSE(message)
	if index == noIndex {
		return c.sentEvent(message)
	}

	return c.endedBy(index, message), true
}

// everyEVSE returns the index of the instruction for every EVSE that the
// message completes, and noIndex when it completes none, or first an older one
// for one message.
func (c ChargingStation) everyEVSE(message Message) int {
	index := slices.IndexFunc(c.triggered, func(kept Instruction) bool {
		return kept.allows(message) && c.ends(kept, message)
	})
	if index != noIndex && c.triggered[index].Once {
		return noIndex
	}

	return index
}

// complete ends the oldest instruction that the message completes. Without one,
// it notes the message in the oldest instruction that allows it.
func (c ChargingStation) complete(message Message) (ChargingStation, bool) {
	ended, changed := c.without(func(kept Instruction) bool {
		return kept.allows(message) && c.ends(kept, message)
	})
	if changed || message.EvseId == nil {
		return ended, changed
	}

	index := slices.IndexFunc(c.triggered, func(kept Instruction) bool {
		return kept.allows(message)
	})
	if index == noIndex {
		return c, false
	}

	return c.note(index, message), true
}

// note returns c with the message noted in the instruction at index.
func (c ChargingStation) note(index int, message Message) ChargingStation {
	c.triggered = slices.Clone(c.triggered)
	c.triggered[index] = c.triggered[index].after(message)

	return c
}

// after returns the instruction after the message came for it. Another message
// of the same connector or EVSE is not for it.
func (i Instruction) after(message Message) Instruction {
	i = i.clone()

	connector, ok := connectorOf(message)

	switch {
	case ok:
		i.Connectors = append(i.Connectors, connector)
	case message.EvseId != nil:
		i.Done = append(i.Done, *message.EvseId)
	default:
	}

	return i
}

// ends reports whether the message completes the instruction.
func (c ChargingStation) ends(kept Instruction, message Message) bool {
	switch {
	case kept.Once,
		c.registration == types.RegistrationStatusEnumTypeAccepted:
		return true
	case message.Action == ocpp21j.ActionNotifyReport:
		return kept.RequestId != nil
	default:
		return message.EvseId == nil &&
			c.registration != types.RegistrationStatusEnumTypePending
	}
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

	c.triggered = withoutIndex(c.triggered, index)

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
// send the message.
func (c ChargingStation) instructed(message Message) bool {
	if c.isRepeated(message) {
		return true
	}

	if message.isEvent() {
		_, asked := c.sentEvent(message)

		return asked
	}

	return slices.ContainsFunc(c.open().triggered, func(kept Instruction) bool {
		return kept.allows(message)
	})
}

// allows reports whether the Charging Station accepted the instruction and may
// send the message for it: no message of the same EVSE came yet, or of the same
// connector for a StatusNotificationRequest. For a TransactionEventRequest, see
// [ChargingStation.sentEvent] too.
func (i Instruction) allows(message Message) bool {
	if !i.Accepted || !i.covers(message) {
		return false
	}

	connector, ok := connectorOf(message)
	if ok && slices.Contains(i.Connectors, connector) {
		return false
	}

	// An older version stored the EVSE of a StatusNotificationRequest here.
	return message.EvseId == nil || !slices.Contains(i.Done, *message.EvseId)
}

// connectorOf returns the connector that a StatusNotificationRequest is about.
// Every other message is about an EVSE, also when it names a connector.
func connectorOf(message Message) (Connector, bool) {
	var none Connector

	if message.Action != ocpp21j.ActionStatusNotification ||
		message.EvseId == nil || message.ConnectorId == nil {
		return none, false
	}

	return Connector{
		EvseId: *message.EvseId, ConnectorId: *message.ConnectorId,
	}, true
}

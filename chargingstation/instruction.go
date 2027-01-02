package chargingstation

import (
	"slices"
	"strings"

	"github.com/evcorehq/ocpp21j"
	types "github.com/evcorehq/ocpp21types"
)

const (
	// maxInstructions bounds the instructions that a ChargingStation keeps. The
	// CSMS has one CALL in flight, so only instructions that got no
	// answer add up.
	maxInstructions = 64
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

// isAnonymous reports whether m says neither which EVSE nor which transaction
// it is about.
func (m Message) isAnonymous() bool {
	return m.EvseId == nil && m.TransactionId == nil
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
// sent the message. A store can keep it as JSON.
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
	// Transactions holds the transactions whose TransactionEventRequest came.
	// That message may leave out its EVSE (E01.FR.16).
	Transactions []string `json:"transactions,omitempty"`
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
	i.Done = slices.Clone(i.Done)
	i.Transactions = slices.Clone(i.Transactions)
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
		// What the station accepted goes last.
		oldest := max(slices.IndexFunc(kept, isUnanswered), first)
		kept = slices.Delete(kept, oldest, oldest+one)
	}

	kept = append(kept, instruction.clone())
	c.triggered = kept

	return c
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
// completed, in the order of [ChargingStation.Trigger].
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
// connector one StatusNotificationRequest, also when
// the status becomes Pending after the first one. An accepted Charging Station
// needs no instruction to send, so its first message ends the instruction. It
// then does not count in a later Pending (B02.FR.09). Before the first boot,
// only a message that names no EVSE does so.
//
// A TransactionEventRequest names its EVSE only once (E01.FR.16). One that
// names none can count for the instruction of any EVSE: see [widened].
func (c ChargingStation) Sent(message Message) (ChargingStation, bool) {
	if c.registration == types.RegistrationStatusEnumTypePending &&
		message.TransactionId != nil {
		return c.sentEvent(message)
	}

	return c.complete(message)
}

// sentEvent is Sent for an event of a transaction, while the registration
// status is Pending. The event counts for the first of these instructions, so
// that the ones that stay allow every event that can still come:
//
//   - an instruction for the EVSE that the event names;
//   - one for every EVSE, which allows one event of each transaction;
//   - any other one.
func (c ChargingStation) sentEvent(message Message) (ChargingStation, bool) {
	if message.EvseId != nil {
		ended, changed := c.without(func(kept Instruction) bool {
			return kept.Once && kept.EvseId != nil && kept.allows(message)
		})
		if changed {
			return ended, true
		}
	}

	index := slices.IndexFunc(c.triggered, func(kept Instruction) bool {
		return !kept.Once && kept.allows(message)
	})
	if index != noIndex {
		return c.note(index, message), true
	}

	return c.widened(message).without(func(kept Instruction) bool {
		return kept.allows(message)
	})
}

// complete ends the oldest instruction that the message completes. Without one,
// it notes the message in the oldest instruction that allows it.
func (c ChargingStation) complete(message Message) (ChargingStation, bool) {
	ended, changed := c.without(func(kept Instruction) bool {
		return kept.allows(message) && c.ends(kept, message)
	})
	if changed || message.isAnonymous() {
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

// widened returns c before one of the instructions for the message ends. When
// they are for different EVSEs, nobody can tell which one the message
// completes. So each of them then counts for any EVSE. Their number stays the
// same, and the station can send as many messages as before.
func (c ChargingStation) widened(message Message) ChargingStation {
	allows := func(kept Instruction) bool { return kept.allows(message) }

	oldest := slices.IndexFunc(c.triggered, allows)
	if oldest == noIndex {
		return c
	}

	evseId := c.triggered[oldest].EvseId
	if !slices.ContainsFunc(c.triggered, func(kept Instruction) bool {
		return allows(kept) && !isSame(kept.EvseId, evseId)
	}) {
		return c
	}

	c.triggered = slices.Clone(c.triggered)
	for index, kept := range c.triggered {
		if allows(kept) {
			c.triggered[index].EvseId = nil
			c.triggered[index].ConnectorId = nil
		}
	}

	return c
}

// isSame reports whether two optional values are both absent or equal.
func isSame(one, other *int32) bool {
	if one == nil || other == nil {
		return one == other
	}

	return *one == *other
}

// after returns the instruction after the message came for it. Another message
// of the same connector, EVSE or transaction is not for it.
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

	if message.TransactionId != nil {
		i.Transactions = append(i.Transactions, *message.TransactionId)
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
// send the message.
func (c ChargingStation) instructed(message Message) bool {
	return slices.ContainsFunc(c.triggered, func(kept Instruction) bool {
		return kept.allows(message)
	})
}

// has reports whether the event of the transaction came. The case of a
// transactionId does not count (Part 2, 2.1.4).
func (i Instruction) has(transactionId *string) bool {
	return transactionId != nil &&
		slices.ContainsFunc(i.Transactions, func(came string) bool {
			return strings.EqualFold(came, *transactionId)
		})
}

// allows reports whether the Charging Station accepted the instruction and may
// send the message for it: no message of the same EVSE came yet, or of the same
// connector for a StatusNotificationRequest, or of the same transaction.
func (i Instruction) allows(message Message) bool {
	if !i.Accepted || !i.covers(message) {
		return false
	}

	connector, ok := connectorOf(message)
	if ok && slices.Contains(i.Connectors, connector) ||
		i.has(message.TransactionId) {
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

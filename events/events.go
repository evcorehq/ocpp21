package events

import (
	"encoding/json"
	"time"

	"github.com/evcorehq/ocpp21j"
)

// The names of the events of a connection.
const (
	nameConnected    = "Connected"
	nameDisconnected = "Disconnected"
)

// nameCallRefused is the name of the event of a refused CALL.
const nameCallRefused = "CallRefused"

// Event is a domain event of the OCPP 2.1 engine: a [Connected], a
// [Disconnected], a [MessageReceived] or a [CallRefused].
type Event interface {
	// EventName returns the name of the event type. For a message it is the
	// Action, such as "BootNotification".
	EventName() string
}

// Connected tells that the Charging Station opened its WebSocket connection
// (Part 4, section 3).
type Connected struct {
	// Subprotocol is the subprotocol agreed in the handshake (section 3.1.2).
	Subprotocol string
}

// EventName returns "Connected".
func (Connected) EventName() string {
	return nameConnected
}

// Disconnected tells that the WebSocket connection of the Charging Station
// closed.
type Disconnected struct {
	// Code is the WebSocket close code (RFC 6455, section 7.4).
	Code uint16
	// Reason is the close reason. It is empty when there was none.
	Reason string
}

// EventName returns "Disconnected".
func (Disconnected) EventName() string {
	return nameDisconnected
}

// MessageReceived tells that the Charging Station sent a request and that the
// CSMS answered it, or that it sent a SEND message.
type MessageReceived struct {
	// Action is the Action of the request.
	Action ocpp21j.Action
	// Request is the request of the Charging Station, as the JSON of the
	// spec.
	Request json.RawMessage
	// Response is the answer of the CSMS, as the JSON of the spec. It is nil
	// for a SEND message, which has no answer (Part 4, section 4.2.4).
	Response json.RawMessage
}

// EventName returns the Action.
func (m MessageReceived) EventName() string {
	return m.Action.String()
}

// CallRefused tells that the CSMS answered a CALL with a CALLERROR, because its
// payload breaks a rule or because the CSMS does not handle its Action (Part 4,
// section 4.2.3). The CSMS applied nothing of the CALL.
//
// The Charging Station discards a TransactionEventRequest after its last
// attempt (E13.FR.04). The event keeps the payload, so what the message
// reported is not lost.
type CallRefused struct {
	// Action is the Action of the CALL. It can be one that OCPP 2.1 does not
	// have.
	Action ocpp21j.Action
	// MessageId is the message ID of the CALL.
	MessageId ocpp21j.MessageId
	// ErrorCode is the errorCode of the CALLERROR (Part 4, Table 9).
	ErrorCode ocpp21j.ErrorCode
	// ErrorDescription is the errorDescription of the CALLERROR. For a payload
	// that breaks a rule, it names the field and the rule.
	ErrorDescription string
	// Payload is the payload of the CALL, as the Charging Station sent it. It
	// can break the spec: check each value before you use it.
	Payload json.RawMessage
}

// EventName returns "CallRefused".
func (CallRefused) EventName() string {
	return nameCallRefused
}

// Record is an event with its Charging Station and the time the CSMS received
// the message that caused it. The store keeps each event as a Record.
type Record struct {
	// Identity is the identity of the Charging Station.
	Identity ocpp21j.ChargingStationIdentity
	// Event is the domain event.
	Event Event
	// ReceivedAt is the time the CSMS received the message.
	ReceivedAt time.Time
}

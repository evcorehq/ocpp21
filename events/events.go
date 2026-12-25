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

// Event is a domain event of the OCPP 2.1 engine: a [Connected], a
// [Disconnected] or a [MessageReceived].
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

package dispatch

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/evcorehq/ocpp21/chargingstation"
	"github.com/evcorehq/ocpp21/decider"
	"github.com/evcorehq/ocpp21/events"
	"github.com/evcorehq/ocpp21/store"
	"github.com/evcorehq/ocpp21j"
)

// DeciderTimeout is how long the Dispatcher waits for an answer of the
// Decider before it sends the fallback.
//
// The answer must reach the Charging Station before the station stops
// waiting, or it is lost. The station waits for its messageTimeout, and
// ocppcore uses 30 seconds by default. Ten seconds leaves the rest of that
// time for the store and the transport.
const DeciderTimeout = 10 * time.Second

// BootRetryInterval is the interval, in seconds, of the
// BootNotificationResponse with status Pending that the Dispatcher sends when
// the Decider gives no answer: the time before the Charging Station sends the
// next BootNotificationRequest (B02.FR.08).
const BootRetryInterval = 15

// emptyDetails is the errorDetails of a CallError without details (Part 4,
// Table 7).
const emptyDetails = `{}`

// The error formats of the package.
const (
	wrapAction   = "dispatch: %s: %w"
	wrapResponse = "dispatch: %s response: %w"
)

var (
	// errNoAnswer is the fault behind CALLERROR InternalError when the
	// Decider gives no answer and the spec defines no fallback (ADR 0017).
	errNoAnswer = errors.New("no answer from the Decider")
	// errOtherType is a signed message that holds another type of message.
	errOtherType = errors.New("the signed message holds another type")
	// errNoDecider is errNoAnswer when no Decider is set.
	errNoDecider = fmt.Errorf("%w: none is set", errNoAnswer)
)

// Config holds what a Dispatcher needs.
type Config struct {
	// Store keeps what the Charging Stations report, and the events.
	Store store.Store
	// Decider gives the business answers of the CSMS. When it is nil, every
	// business answer is the fallback of the spec.
	Decider decider.Decider
	// Now returns the current time of the CSMS. When it is nil, the
	// Dispatcher uses time.Now.
	Now func() time.Time
	// ReceivedAt is when the message arrived, for a Dispatcher that handles
	// one message. Its events carry that time. The answers carry the current
	// time, also when the message had to wait. When ReceivedAt is zero, the
	// events carry the current time too.
	ReceivedAt time.Time
}

// Dispatcher answers the CALLs of Charging Stations. It is safe for concurrent
// use when its Store and Decider are, as long as the caller handles the CALLs
// of one Charging Station one at a time.
//
// The zero value is not a valid Dispatcher. Use [New].
type Dispatcher struct {
	store   store.Store
	decider decider.Decider
	now     func() time.Time
	// receivedAt returns when the message arrived.
	receivedAt func() time.Time
}

// New returns a Dispatcher with the given Config.
func New(config Config) *Dispatcher {
	now := config.Now
	if now == nil {
		now = time.Now
	}

	receivedAt := now
	if !config.ReceivedAt.IsZero() {
		receivedAt = func() time.Time { return config.ReceivedAt }
	}

	return &Dispatcher{
		store:      config.Store,
		decider:    config.Decider,
		now:        now,
		receivedAt: receivedAt,
	}
}

// HandleCall answers a CALL of the Charging Station with the given identity.
// It returns the CallResult or the CallError that answers it, with the message
// ID of the CALL (Part 4, section 4.1.4).
//
// It handles a signed CALL as the normal message in it (Part 4, section 7.2).
// It does not check the signature, which that section leaves open: the caller
// has the CALL. A signed CALL that holds no message gets the CALLERROR
// FormatViolation.
//
// The message is always set. When the CSMS failed, the error tells the caller
// why, so that it can log it. The message is then a CallError, for example
// after a fault of the store. Or it is the fallback for an answer that the
// Decider did not give, or that breaks the spec.
//
// A CallError for a fault of the Charging Station, such as a Payload that
// breaks a rule, comes with a nil error. The store then has an
// [events.CallRefused] with the payload, unless the CSMS has only not accepted
// the Charging Station yet.
//
//nolint:ireturn // The answer is a CallResult or a CallError.
func (d *Dispatcher) HandleCall(
	ctx context.Context,
	identity ocpp21j.ChargingStationIdentity,
	call ocpp21j.Call,
) (ocpp21j.Message, error) {
	station, err := d.station(ctx, identity)
	if err != nil {
		return internalError(call.MessageId(), err)
	}

	signed := call

	call, err = normal(call)
	if err != nil {
		return d.refuseSigned(ctx, station, signed, err)
	}

	message, _ := messageOf(call)
	if !station.MaySend(message) {
		return refuseStation(call.MessageId())
	}

	handle, known := handlers()[call.Action()]
	if !known {
		return d.refuseAction(ctx, identity, call)
	}

	payload, err := handle(ctx, d, station, call.Payload())
	if err != nil {
		err = fmt.Errorf(wrapAction, call.Action(), err)
	}

	if payload == nil {
		return d.refuse(ctx, identity, call, err)
	}

	return d.accept(ctx, station, call, payload, err)
}

// accept ends the instruction that a CALL completes, and answers the CALL with
// the payload and the fault of its handler. When the store cannot save the end,
// the answer is a CallError: after a CALLRESULT, the station could send the
// message of one trigger again (B02.FR.09).
//
//nolint:ireturn // The answer is a CallResult or a CallError.
func (d *Dispatcher) accept(
	ctx context.Context,
	station chargingstation.ChargingStation,
	call ocpp21j.Call,
	payload json.RawMessage,
	fault error,
) (ocpp21j.Message, error) {
	err := d.completed(ctx, station, call)
	if err != nil {
		return internalError(call.MessageId(), errors.Join(fault, err))
	}

	result, err := ocpp21j.NewCallResult(call.MessageId(), payload)
	if err != nil {
		return internalError(
			call.MessageId(), fmt.Errorf(wrapResponse, call.Action(), err),
		)
	}

	return result, fault
}

// request is a message that has an Action: a CALL or a SEND.
type request interface {
	ocpp21j.Message
	Action() ocpp21j.Action
}

// signedSuffix ends the Action of a signed message (Part 4, section 7.1).
const signedSuffix = "-Signed"

// normal returns the message in a signed CALL or SEND, and any other as it is:
// "When a Charging Station or CSMS receives a signed message, it SHALL extract
// the encapsulated normal message" (Part 4, section 7.2).
//
//nolint:ireturn // T is the type of message.
func normal[T request](message T) (T, error) {
	if !message.Action().IsSigned() {
		return message, nil
	}

	extracted, _, err := ocpp21j.ExtractSigned(message)
	if err != nil {
		return message, fmt.Errorf(wrapAction, message.Action(), err)
	}

	normal, ok := extracted.(T)
	if !ok {
		// Unreachable: ExtractSigned keeps the message type.
		return message, fmt.Errorf(wrapAction, message.Action(), errOtherType)
	}

	return normal, nil
}

// unsigned returns the Action of the normal message in a signed one (Part 4,
// section 7.1), and any other Action as it is.
func unsigned(action ocpp21j.Action) ocpp21j.Action {
	return ocpp21j.Action(strings.TrimSuffix(string(action), signedSuffix))
}

// refuseSigned answers a signed CALL that holds no message. A Charging Station
// that may not send its Action yet gets the answer that the normal CALL gets.
func (d *Dispatcher) refuseSigned(
	ctx context.Context,
	station chargingstation.ChargingStation,
	call ocpp21j.Call,
	fault error,
) (ocpp21j.CallError, error) {
	message, _ := messageOf(call)
	message.Action = unsigned(message.Action)

	if !station.MaySend(message) {
		return refuseStation(call.MessageId())
	}

	return d.reject(
		ctx, station.Identity(), call, ocpp21j.ErrorCodeFormatViolation,
		shorten(fault.Error()),
	)
}

// station returns the Charging Station with the identity, or a new one when
// the store has none.
func (d *Dispatcher) station(
	ctx context.Context,
	identity ocpp21j.ChargingStationIdentity,
) (chargingstation.ChargingStation, error) {
	station, err := d.store.ChargingStation(ctx, identity)
	if errors.Is(err, store.ErrNotFound) {
		return chargingstation.New(identity), nil
	}

	if err != nil {
		return station, fmt.Errorf("dispatch: load: %w", err)
	}

	return station, nil
}

// record returns the event of a message that the Dispatcher answered.
func (d *Dispatcher) record(
	identity ocpp21j.ChargingStationIdentity,
	action ocpp21j.Action,
	request, response json.RawMessage,
) events.Record {
	return events.Record{
		Identity: identity,
		Event: events.MessageReceived{
			Action: action, Request: request, Response: response,
		},
		ReceivedAt: d.receivedAt(),
	}
}

// refuseStation answers a CALL that the Charging Station may not send before
// the CSMS accepted it (B01.FR.10, B02.FR.09, B03.FR.07).
func refuseStation(
	messageId ocpp21j.MessageId,
) (ocpp21j.CallError, error) {
	return newCallError(
		messageId,
		ocpp21j.ErrorCodeSecurityError,
		"The CSMS has not accepted the Charging Station",
	)
}

// refuseAction answers a CALL whose Action has no handler (Part 4, Table 9).
func (d *Dispatcher) refuseAction(
	ctx context.Context,
	identity ocpp21j.ChargingStationIdentity,
	call ocpp21j.Call,
) (ocpp21j.CallError, error) {
	if !call.Action().IsValid() {
		return d.reject(
			ctx, identity, call, ocpp21j.ErrorCodeNotImplemented,
			"Requested Action is not known by receiver",
		)
	}

	return d.reject(
		ctx, identity, call, ocpp21j.ErrorCodeNotSupported,
		"Requested Action is recognized but not supported by the receiver",
	)
}

// refuse answers a CALL whose handler failed. A Payload that breaks a rule
// gets the ErrorCode that ocpp21j names for its first fault. Any other fault
// is an InternalError of the CSMS, and refuse returns it.
func (d *Dispatcher) refuse(
	ctx context.Context,
	identity ocpp21j.ChargingStationIdentity,
	call ocpp21j.Call,
	err error,
) (ocpp21j.CallError, error) {
	fault, ok := errors.AsType[*ocpp21j.PayloadError](err)
	if !ok || errors.Is(err, errResponse) || errors.Is(err, errNoAnswer) {
		return internalError(call.MessageId(), err)
	}

	return d.reject(
		ctx, identity, call, fault.ErrorCode, shorten(fault.Error()),
	)
}

// reject answers a CALL with the given code and description, and saves the
// [events.CallRefused]. When the event cannot be saved, the answer is an
// InternalError, as for each fault of the store: a report that is lost is
// never acknowledged.
func (d *Dispatcher) reject(
	ctx context.Context,
	identity ocpp21j.ChargingStationIdentity,
	call ocpp21j.Call,
	code ocpp21j.ErrorCode,
	description string,
) (ocpp21j.CallError, error) {
	err := d.store.SaveEvents(ctx, events.Record{
		Identity: identity,
		Event: events.CallRefused{
			Action:           call.Action(),
			MessageId:        call.MessageId(),
			ErrorCode:        code,
			ErrorDescription: description,
			Payload:          call.Payload(),
		},
		ReceivedAt: d.receivedAt(),
	})
	if err != nil {
		return internalError(
			call.MessageId(), fmt.Errorf("dispatch: save refusal: %w", err),
		)
	}

	return newCallError(call.MessageId(), code, description)
}

// maxDescription is the maximum length of an errorDescription, in characters
// (Part 4, Table 7).
const maxDescription = 255

// shorten returns the text without what does not fit in an errorDescription.
func shorten(text string) string {
	characters := []rune(text)

	return string(characters[:min(maxDescription, len(characters))])
}

// internalError answers with CALLERROR InternalError and returns err, the
// fault of the CSMS.
func internalError(
	messageId ocpp21j.MessageId,
	err error,
) (ocpp21j.CallError, error) {
	message, buildErr := newCallError(
		messageId,
		ocpp21j.ErrorCodeInternalError,
		"An internal error occurred and the receiver was not able to "+
			"process the requested Action successfully",
	)

	return message, errors.Join(err, buildErr)
}

// newCallError returns the CallError with the given code and description,
// and no details.
func newCallError(
	messageId ocpp21j.MessageId,
	code ocpp21j.ErrorCode,
	description string,
) (ocpp21j.CallError, error) {
	callError, err := ocpp21j.NewCallError(
		messageId, code, description, json.RawMessage(emptyDetails),
	)
	if err != nil {
		return callError, fmt.Errorf("dispatch: build CallError: %w", err)
	}

	return callError, nil
}

// decide calls ask with the Decider and a context that ends after
// [DeciderTimeout]. It returns [errNoDecider] when no Decider is set, and an
// error that wraps [errNoAnswer] when the Decider gives no answer or a wrong
// one. The caller then sends the fallback.
//
//nolint:ireturn // A is the answer type of one Decider method.
func decide[A any](
	ctx context.Context,
	dispatcher *Dispatcher,
	ask func(ctx context.Context, csms decider.Decider) (A, error),
) (A, error) {
	if dispatcher.decider == nil {
		var none A

		return none, errNoDecider
	}

	ctx, cancel := context.WithTimeout(ctx, DeciderTimeout)
	defer cancel()

	answer, err := ask(ctx, dispatcher.decider)
	if err != nil {
		return answer, fmt.Errorf("%w: %w", errNoAnswer, err)
	}

	return answer, nil
}

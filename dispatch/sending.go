package dispatch

import (
	"context"
	"errors"
	"fmt"

	"github.com/evcorehq/ocpp21j"
)

// ErrNotAccepted reports a CALL that the CSMS may not send, because it has not
// accepted the Charging Station (B02.FR.05 and B03.FR.03).
var ErrNotAccepted = errors.New(
	"dispatch: the CSMS has not accepted the Charging Station",
)

// ErrInvalidCall reports a CALL that the CSMS must not send: its request has a
// missing or wrong field, it breaks a rule that the spec gives to the CSMS, or
// only a Charging Station sends its message.
var ErrInvalidCall = errors.New("dispatch: invalid CALL")

// Sending refuses a CALL of the CSMS that the registration status of the
// Charging Station does not allow, with [ErrNotAccepted]: every CALL in status
// Rejected (B03.FR.03), and RequestStartTransaction and RequestStopTransaction
// in status Pending (B02.FR.05).
//
// It refuses a CALL that breaks a rule that the spec gives to the CSMS, with
// [ErrInvalidCall]. The text of the error names the field and the ID of the
// rule, such as K01.FR.03. The package documentation lists the rules.
// It refuses a request with a missing or wrong field, and a message that the
// CSMS does not send, in the same way. For a signed CALL, it does all this with
// the normal message in it (Part 4, section 7.2). It does not check the
// signature.
//
// It checks the CALL before the registration status, so an invalid CALL to a
// station in status Rejected returns [ErrInvalidCall].
//
// It also notes the message that a CALL asks the Charging Station for, with
// TriggerMessage, GetBaseReport or GetReport. While the registration status is
// Pending, the station may send that message (B02.FR.02) once
// [Dispatcher.Answered] got the answer that accepts the CALL. The status can
// become Pending after the CALL went out, so Sending notes it in every status.
// Call [Dispatcher.Discard] when the CALL never goes out.
//
// Call it before the CALL is sent, while no CALL of the same Charging Station
// is handled.
func (d *Dispatcher) Sending(
	ctx context.Context,
	identity ocpp21j.ChargingStationIdentity,
	call ocpp21j.Call,
) error {
	call, err := normal(call)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrInvalidCall, err)
	}

	err = checkCall(call)
	if err != nil {
		return err
	}

	station, err := d.station(ctx, identity)
	if err != nil {
		return err
	}

	if !station.MayReceive(call.Action()) {
		return fmt.Errorf("%w: %s", ErrNotAccepted, call.Action())
	}

	// An unanswered instruction of an earlier CALL with this message ID is
	// over, also when this CALL asks for no message.
	station, changed := station.Refuse(call.MessageId().String())

	instruction, asked := askedFor(call)
	if asked {
		station, changed = station.Trigger(instruction), true
	}

	if !changed {
		return nil
	}

	return d.save(ctx, station)
}

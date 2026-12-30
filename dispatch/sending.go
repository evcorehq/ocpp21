package dispatch

import (
	"context"
	"errors"
	"fmt"

	"github.com/evcorehq/ocpp21j"
	types "github.com/evcorehq/ocpp21types"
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
// CSMS does not send, in the same way. It does not look into a signed message:
// check its request before you sign it.
//
// It checks the CALL before the registration status, so an invalid CALL to a
// station in status Rejected returns [ErrInvalidCall].
//
// While the registration status is Pending, it also notes the message that a
// CALL asks the Charging Station for, with TriggerMessage, GetBaseReport or
// GetReport. The station may send that message (B02.FR.02) once
// [Dispatcher.Answered] got the answer that accepts the CALL.
//
// Call it before the CALL is sent, while no CALL of the same Charging Station
// is handled.
func (d *Dispatcher) Sending(
	ctx context.Context,
	identity ocpp21j.ChargingStationIdentity,
	call ocpp21j.Call,
) error {
	err := checkCall(call)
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

	if station.RegistrationStatus() !=
		types.RegistrationStatusEnumTypePending {
		return nil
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

	err = d.store.SaveChargingStation(ctx, station)
	if err != nil {
		return fmt.Errorf("dispatch: save: %w", err)
	}

	return nil
}

package dispatch

import (
	"context"
	"errors"
	"fmt"

	"github.com/evcorehq/ocpp21j"
	"github.com/evcorehq/ocpp21messages/triggermessage"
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
// It also notes the message that a CALL asks the Charging Station for, with
// TriggerMessage, GetBaseReport or GetReport. The station may send that message
// while its registration status is Pending (B02.FR.02).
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

	action, asked := askedFor(call)
	if !asked || station.MaySend(action) {
		return nil
	}

	err = d.store.SaveChargingStation(ctx, station.Trigger(action))
	if err != nil {
		return fmt.Errorf("dispatch: save: %w", err)
	}

	return nil
}

// askedFor returns the Action of the message that call asks for, and false
// when it asks for none.
func askedFor(call ocpp21j.Call) (ocpp21j.Action, bool) {
	//nolint:exhaustive // Every other Action asks for no message.
	switch call.Action() {
	case ocpp21j.ActionGetBaseReport, ocpp21j.ActionGetReport:
		return ocpp21j.ActionNotifyReport, true
	case ocpp21j.ActionTriggerMessage:
		request, err := ocpp21j.DecodeRequest[triggermessage.Request](
			call.Payload(),
		)

		action := requested(request)

		return action, err == nil && action.IsValid()
	default:
		return "", false
	}
}

// requested returns the Action of the message that the request asks for. The
// four certificate triggers ask for a SignCertificateRequest. A custom trigger
// can be the name of a message (F06.FR.18). Every other value of
// requestedMessage is the name of its Action.
func requested(request triggermessage.Request) ocpp21j.Action {
	message, custom := request.RequestedMessage(), request.CustomTrigger()

	//nolint:exhaustive // Every other value is an Action.
	switch message {
	case types.MessageTriggerEnumTypeCustomTrigger:
		if custom == nil {
			return ""
		}

		return ocpp21j.Action(custom.Value())
	case types.MessageTriggerEnumTypeSignChargingStationCertificate,
		types.MessageTriggerEnumTypeSignV2GCertificate,
		types.MessageTriggerEnumTypeSignV2G20Certificate,
		types.MessageTriggerEnumTypeSignCombinedCertificate:
		return ocpp21j.ActionSignCertificate
	default:
		return ocpp21j.Action(message)
	}
}

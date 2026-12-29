package dispatch

import (
	"context"
	"errors"
	"fmt"

	"github.com/evcorehq/ocpp21j"
	"github.com/evcorehq/ocpp21messages/setdercontrol"
	"github.com/evcorehq/ocpp21messages/triggermessage"
	types "github.com/evcorehq/ocpp21types"
)

// ErrNotAccepted reports a CALL that the CSMS may not send, because it has not
// accepted the Charging Station (B02.FR.05 and B03.FR.03).
var ErrNotAccepted = errors.New(
	"dispatch: the CSMS has not accepted the Charging Station",
)

// ErrInvalidCall reports a CALL that breaks a rule that the spec gives to the
// CSMS, beyond the fields of the message.
var ErrInvalidCall = errors.New("dispatch: invalid CALL")

// Sending refuses a CALL of the CSMS that the registration status of the
// Charging Station does not allow, with [ErrNotAccepted]: every CALL in status
// Rejected (B03.FR.03), and RequestStartTransaction and RequestStopTransaction
// in status Pending (B02.FR.05).
//
// It refuses a SetDERControlRequest for EnterService or Gradients that is not
// a default control, with [ErrInvalidCall]: these exist only as default
// controls (R04.FR.14).
//
// It refuses a ClearChargingProfileRequest that does not say which profiles to
// clear (K10.FR.02), or that names the purpose
// ChargingStationExternalConstraints or LocalGeneration (K10.FR.06), with
// [ErrInvalidCall].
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
	err := errors.Join(checkDERControl(call), checkClearChargingProfile(call))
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

// checkDERControl returns [ErrInvalidCall] for a SetDERControlRequest with
// isDefault false and a controlType that exists only as a default control
// (R04.FR.14).
func checkDERControl(call ocpp21j.Call) error {
	if call.Action() != ocpp21j.ActionSetDERControl {
		return nil
	}

	request, err := ocpp21j.DecodeRequest[setdercontrol.Request](
		call.Payload(),
	)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrInvalidCall, err)
	}

	defaultOnly := request.ControlType() ==
		types.DERControlEnumTypeEnterService ||
		request.ControlType() == types.DERControlEnumTypeGradients

	if defaultOnly && !request.IsDefault() {
		return fmt.Errorf("%w: isDefault: must be true for EnterService and "+
			"Gradients (R04.FR.14)", ErrInvalidCall)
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

		return requested(request.RequestedMessage()), err == nil
	default:
		return "", false
	}
}

// requested returns the Action of a MessageTriggerEnumType. The three
// certificate triggers ask for a SignCertificateRequest. Every other value is
// the name of its Action.
func requested(message types.MessageTriggerEnumType) ocpp21j.Action {
	//nolint:exhaustive // Every other value is an Action.
	switch message {
	case types.MessageTriggerEnumTypeSignChargingStationCertificate,
		types.MessageTriggerEnumTypeSignV2GCertificate,
		types.MessageTriggerEnumTypeSignCombinedCertificate:
		return ocpp21j.ActionSignCertificate
	default:
		return ocpp21j.Action(message)
	}
}

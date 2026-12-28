package credentials

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/evcorehq/ocpp21j"
	"github.com/evcorehq/ocpp21messages/setnetworkprofile"
	"github.com/evcorehq/ocpp21messages/setvariables"
	types "github.com/evcorehq/ocpp21types"
	"github.com/evcorehq/ocppsecurity"
)

// The Variable of the password (Part 2, Appendix 3). An identifierString is
// case-insensitive.
const (
	securityCtrlr     = "SecurityCtrlr"
	basicAuthPassword = "BasicAuthPassword"
)

// notFound is the index that slices.IndexFunc returns when nothing matches.
const notFound = -1

// ErrInvalidValue reports a password or a security profile that the spec does
// not allow. The CALL is not sent.
var ErrInvalidValue = errors.New("credentials: invalid value")

// Store keeps the password hash and the security profile of each Charging
// Station, with the changes that are still open. The core implements it.
//
// messageId is the message ID of the CALL that makes the change. A Charging
// Station can have more than one open change, because an answer can be lost.
// Accept and Discard do nothing for a messageId that has no open change: the
// CALL changed no credentials, or the answer came twice.
type Store interface {
	// ProposeBasicAuthPassword opens a change of the password. Until it
	// ends, the station can connect with the old password and with the new
	// one. The password of a network profile stays open until the station
	// connects with it (B09.FR.18).
	ProposeBasicAuthPassword(
		ctx context.Context,
		identity ocpp21j.ChargingStationIdentity,
		messageId string,
		hash ocppsecurity.KeyHash,
	) error
	// ProposeSecurityProfile opens a change of the security profile. The
	// profile can be the one that the station has, or a lower one: a network
	// profile for another configuration slot. Then there is nothing to
	// change (A05.FR.07). The change stays open until the station connects
	// with the new profile (A05.FR.06).
	ProposeSecurityProfile(
		ctx context.Context,
		identity ocpp21j.ChargingStationIdentity,
		messageId string,
		profile ocppsecurity.Profile,
	) error
	// Accept ends a change of the password that the station accepted. The old
	// password is no longer right (A01.FR.03).
	Accept(
		ctx context.Context,
		identity ocpp21j.ChargingStationIdentity,
		messageId string,
	) error
	// Discard ends a change that the station refused. The old password
	// (A01.FR.04) and the old profile stay.
	Discard(
		ctx context.Context,
		identity ocpp21j.ChargingStationIdentity,
		messageId string,
	) error
}

// Sending returns the function that opens each change in store. Call it with
// each CALL of the CSMS, before the CALL goes out. It returns
// [ErrInvalidValue], so that the CALL is not sent, for a password that is not
// a passwordString of 16 to 64 characters (A00.FR.205), and for a security
// profile that is not 0 to 3.
func Sending(store Store) func(
	ctx context.Context,
	identity ocpp21j.ChargingStationIdentity,
	call ocpp21j.Call,
) error {
	return func(
		ctx context.Context,
		identity ocpp21j.ChargingStationIdentity,
		call ocpp21j.Call,
	) error {
		//nolint:exhaustive // the other CALLs change no credentials.
		switch call.Action() {
		case ocpp21j.ActionSetVariables:
			return proposePassword(ctx, store, identity, call)
		case ocpp21j.ActionSetNetworkProfile:
			return proposeProfile(ctx, store, identity, call)
		default:
			return nil
		}
	}
}

func proposePassword(
	ctx context.Context,
	store Store,
	identity ocpp21j.ChargingStationIdentity,
	call ocpp21j.Call,
) error {
	request, err := ocpp21j.DecodeRequest[setvariables.Request](
		call.Payload(),
	)
	if err != nil {
		return fmt.Errorf("credentials: SetVariablesRequest: %w", err)
	}

	data := request.SetVariableData()

	index := slices.IndexFunc(data, func(one types.SetVariableDataType) bool {
		return isPassword(one.Component(), one.Variable(), one.AttributeType())
	})
	if index == notFound {
		return nil
	}

	return proposeHash(
		ctx, store, identity, call, data[index].AttributeValue().Value(),
	)
}

func proposeHash(
	ctx context.Context,
	store Store,
	identity ocpp21j.ChargingStationIdentity,
	call ocpp21j.Call,
	password string,
) error {
	hash, err := ocppsecurity.HashBasicAuthPassword(password)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrInvalidValue, err)
	}

	err = store.ProposeBasicAuthPassword(
		ctx, identity, call.MessageId().String(), hash,
	)
	if err != nil {
		return fmt.Errorf("credentials: propose the password: %w", err)
	}

	return nil
}

func proposeProfile(
	ctx context.Context,
	store Store,
	identity ocpp21j.ChargingStationIdentity,
	call ocpp21j.Call,
) error {
	request, err := ocpp21j.DecodeRequest[setnetworkprofile.Request](
		call.Payload(),
	)
	if err != nil {
		return fmt.Errorf("credentials: SetNetworkProfileRequest: %w", err)
	}

	data := request.ConnectionData()

	profile := ocppsecurity.Profile(data.SecurityProfile().Value())
	if !profile.IsValid() {
		return fmt.Errorf(
			"%w: securityProfile: must be 0, 1, 2 or 3", ErrInvalidValue,
		)
	}

	password := data.BasicAuthPassword()
	if password != nil {
		err = proposeHash(ctx, store, identity, call, password.Value())
		if err != nil {
			return err
		}
	}

	err = store.ProposeSecurityProfile(
		ctx, identity, call.MessageId().String(), profile,
	)
	if err != nil {
		return fmt.Errorf("credentials: propose the profile: %w", err)
	}

	return nil
}

// Answered returns the function that ends each change in store with the answer
// of the Charging Station. Call it with the Action and the message ID of the
// CALL that answer ends:
//
//   - SetVariables with Accepted: Store.Accept.
//   - Another status, or a CALLERROR: Store.Discard.
//   - SetNetworkProfile with Accepted, RebootRequired, or a response that
//     breaks the spec: the change stays open. The station uses a network
//     profile only once it connects with it, so the old credentials stay
//     right until then.
func Answered(store Store) func(
	ctx context.Context,
	identity ocpp21j.ChargingStationIdentity,
	action ocpp21j.Action,
	messageId string,
	answer ocpp21j.Message,
) error {
	return func(
		ctx context.Context,
		identity ocpp21j.ChargingStationIdentity,
		action ocpp21j.Action,
		messageId string,
		answer ocpp21j.Message,
	) error {
		end := endOf(store, action, answer)
		if end == nil {
			return nil
		}

		err := end(ctx, identity, messageId)
		if err != nil {
			return fmt.Errorf("credentials: end the change: %w", err)
		}

		return nil
	}
}

// endFunc is Store.Accept or Store.Discard.
type endFunc func(
	ctx context.Context,
	identity ocpp21j.ChargingStationIdentity,
	messageId string,
) error

// endOf returns the method of store that ends the change with this answer, or
// nil when there is no change or it stays open.
func endOf(
	store Store,
	action ocpp21j.Action,
	answer ocpp21j.Message,
) endFunc {
	if action != ocpp21j.ActionSetVariables &&
		action != ocpp21j.ActionSetNetworkProfile {
		return nil
	}

	result, ok := answer.(ocpp21j.CallResult)

	switch {
	case !ok:
		return store.Discard
	case action == ocpp21j.ActionSetVariables:
		return endOfPassword(store, result)
	default:
		return endOfProfile(store, result)
	}
}

// endOfPassword reads the result of the password. A response that breaks the
// spec ends nothing: the caller of the CALL reports it.
func endOfPassword(store Store, result ocpp21j.CallResult) endFunc {
	response, err := ocpp21j.DecodeResponse[setvariables.Response](
		result.Payload(),
	)
	if err != nil {
		return nil
	}

	for _, one := range response.SetVariableResult() {
		if isPassword(one.Component(), one.Variable(), one.AttributeType()) {
			return endOfStatus(store, one.AttributeStatus())
		}
	}

	return nil
}

func endOfStatus(
	store Store,
	status types.SetVariableStatusEnumType,
) endFunc {
	//nolint:exhaustive // every other status refuses the value.
	switch status {
	case types.SetVariableStatusEnumTypeAccepted:
		return store.Accept
	case types.SetVariableStatusEnumTypeRebootRequired:
		return nil
	default:
		return store.Discard
	}
}

func endOfProfile(store Store, result ocpp21j.CallResult) endFunc {
	response, err := ocpp21j.DecodeResponse[setnetworkprofile.Response](
		result.Payload(),
	)

	if err != nil ||
		response.Status() == types.SetNetworkProfileStatusEnumTypeAccepted {
		return nil
	}

	return store.Discard
}

// isPassword reports whether the value is the password that the station uses.
// attributeType is Actual when it is absent.
func isPassword(
	component types.ComponentType,
	variable types.VariableType,
	attribute *types.AttributeEnumType,
) bool {
	return strings.EqualFold(component.Name().Value(), securityCtrlr) &&
		strings.EqualFold(variable.Name().Value(), basicAuthPassword) &&
		(attribute == nil || *attribute == types.AttributeEnumTypeActual)
}

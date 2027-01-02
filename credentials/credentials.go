package credentials

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/evcorehq/ocpp21j"
	"github.com/evcorehq/ocpp21messages/setnetworkprofile"
	"github.com/evcorehq/ocpp21messages/setvariables"
	types "github.com/evcorehq/ocpp21types"
	"github.com/evcorehq/ocppsecurity"
)

// The Components and the Variables of the credentials (Part 2, Appendix 3). An
// identifierString is case-insensitive.
const (
	securityCtrlr        = "SecurityCtrlr"
	networkConfiguration = "NetworkConfiguration"
	basicAuthPassword    = "BasicAuthPassword"
	securityProfile      = "SecurityProfile"
)

// noSlot stands for the credentials that no network profile holds: the
// password of SecurityCtrlr.
const noSlot = ""

// ErrInvalidValue reports a password or a security profile that the spec does
// not allow. The CALL is not sent.
var ErrInvalidValue = errors.New("credentials: invalid value")

// errProfile reports a value that is no security profile.
var errProfile = fmt.Errorf(
	"%w: securityProfile: must be 0, 1, 2 or 3", ErrInvalidValue,
)

// Store keeps the password hashes and the security profile of each Charging
// Station, with the changes that are still open. The core implements it.
//
// messageId is the message ID of the CALL that makes the change. A Charging
// Station can have more than one open change, because an answer can be lost.
// The methods that end a change do nothing for a messageId that has no open
// change: the CALL changed no credentials, or the answer came twice.
//
// slot is the configurationSlot of the network profile that holds the value,
// such as "1". It is empty for the password of SecurityCtrlr. A station uses
// the password of the network profile that it connects with, and the one of
// SecurityCtrlr when that profile has none (B09.FR.16 and B09.FR.18). So each
// slot has a password of its own, next to the one of SecurityCtrlr.
type Store interface {
	// ProposeBasicAuthPassword opens a change of the password of the slot.
	// Until it ends, the station can connect with the old password and with
	// the new one. A change for a slot stays open until the station connects
	// with it (B09.FR.18). It then replaces the password of that slot only.
	//
	// The zero hash takes the password of the slot away: the station uses the
	// one of SecurityCtrlr there from now on (B09.FR.16). This change ends
	// when the station accepts it. When the slot has no password, there is
	// nothing to change.
	ProposeBasicAuthPassword(
		ctx context.Context,
		identity ocpp21j.ChargingStationIdentity,
		messageId, slot string,
		hash ocppsecurity.KeyHash,
	) error
	// ProposeSecurityProfile opens a change of the security profile. The
	// profile can be the one that the station has. Then there is nothing to
	// change. The store refuses a lower one, because the CSMS may not let the
	// station connect with it (A05.FR.07). The change stays open until the
	// station connects with the new profile (A05.FR.06).
	ProposeSecurityProfile(
		ctx context.Context,
		identity ocpp21j.ChargingStationIdentity,
		messageId, slot string,
		profile ocppsecurity.Profile,
	) error
	// Accept ends a change of the password of SecurityCtrlr that the station
	// accepted. The old password is no longer right (A01.FR.03), and neither
	// is the one of the network profile that the station uses now: the
	// station clears it (B09.FR.27). A password that the same CALL sets for a
	// slot stays open: it has a result of its own, and the station can have
	// refused it (A01.FR.04).
	//
	// For a SetNetworkProfileRequest that the station accepted, Accept ends the
	// password of a slot that the zero hash takes away: the station has stored
	// the profile without it (B09.FR.01). A new password of a slot stays open,
	// and the older ones of that slot end, as in AcceptBasicAuthPassword.
	Accept(
		ctx context.Context,
		identity ocpp21j.ChargingStationIdentity,
		messageId string,
	) error
	// AcceptBasicAuthPassword is Accept for the password of one slot. One
	// SetVariablesRequest can set several Variables, and the station answers
	// each of them. An older change of the same slot ends, because the station
	// has stored this password in its place. This one stays open until the
	// station connects with it (B09.FR.18).
	AcceptBasicAuthPassword(
		ctx context.Context,
		identity ocpp21j.ChargingStationIdentity,
		messageId, slot string,
	) error
	// Discard ends every change of a CALL that the station refused. The old
	// password (A01.FR.04) and the old profile stay.
	Discard(
		ctx context.Context,
		identity ocpp21j.ChargingStationIdentity,
		messageId string,
	) error
	// DiscardBasicAuthPassword is Discard for the password of one slot. One
	// SetVariablesRequest can set several Variables, and the station answers
	// each of them.
	DiscardBasicAuthPassword(
		ctx context.Context,
		identity ocpp21j.ChargingStationIdentity,
		messageId, slot string,
	) error
	// DiscardSecurityProfile is DiscardBasicAuthPassword for the security
	// profile of one slot.
	DiscardSecurityProfile(
		ctx context.Context,
		identity ocpp21j.ChargingStationIdentity,
		messageId, slot string,
	) error
}

// Sending returns the function that opens each change in store. Call it with
// each CALL of the CSMS, before the CALL goes out. For a signed CALL, call it
// with the normal message in it, from ocpp21j.ExtractSigned. It returns
// [ErrInvalidValue], so that the CALL is not sent, for a password that is not
// a passwordString of 16 to 64 characters (A00.FR.205), for a security profile
// that is not 0 to 3, and for a request that sets one of them twice for a slot
// (B05.FR.13). It then opens no change.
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
		var (
			changes []change
			err     error
		)

		//nolint:exhaustive // the other CALLs change no credentials.
		switch call.Action() {
		case ocpp21j.ActionSetVariables:
			changes, err = changesOfVariables(call.Payload())
		case ocpp21j.ActionSetNetworkProfile:
			changes, err = changesOfProfile(call.Payload())
		default:
		}

		if err != nil {
			return err
		}

		return propose(ctx, store, identity, call.MessageId().String(), changes)
	}
}

// change is a new value for one slot. It holds a password or a profile.
type change struct {
	slot     string
	password *ocppsecurity.KeyHash
	profile  *ocppsecurity.Profile
}

// propose opens the changes in store.
func propose(
	ctx context.Context,
	store Store,
	identity ocpp21j.ChargingStationIdentity,
	messageId string,
	changes []change,
) error {
	for _, each := range changes {
		var err error

		if each.password != nil {
			err = store.ProposeBasicAuthPassword(
				ctx, identity, messageId, each.slot, *each.password,
			)
		} else {
			err = store.ProposeSecurityProfile(
				ctx, identity, messageId, each.slot, *each.profile,
			)
		}

		if err != nil {
			return fmt.Errorf("credentials: propose the change: %w", err)
		}
	}

	return nil
}

// changesOfVariables returns the changes of a SetVariablesRequest.
func changesOfVariables(payload json.RawMessage) ([]change, error) {
	request, err := ocpp21j.DecodeRequest[setvariables.Request](payload)
	if err != nil {
		return nil, fmt.Errorf("credentials: SetVariablesRequest: %w", err)
	}

	var changes []change

	for _, data := range request.SetVariableData() {
		value := data.AttributeValue().Value()
		set := credentialOf(
			data.Component(), data.Variable(), data.AttributeType(),
		)

		var each change

		switch set.name {
		case basicAuthPassword:
			each, err = newPassword(set.slot, value)
		case securityProfile:
			each, err = newProfileText(set.slot, value)
		default:
			continue
		}

		if err != nil {
			return nil, err
		}

		changes = append(changes, each)
	}

	return changes, once(changes)
}

// once returns an error when two changes are for the same value of the same
// slot. A request has each Variable once (B05.FR.13).
func once(changes []change) error {
	for index, each := range changes {
		if slices.ContainsFunc(changes[:index], each.isFor) {
			return fmt.Errorf(
				"%w: slot %q: a password or a security profile must be "+
					"there once (B05.FR.13)", ErrInvalidValue, each.slot,
			)
		}
	}

	return nil
}

// isFor reports whether the other change is for the same value of the same
// slot.
func (c change) isFor(other change) bool {
	return c.slot == other.slot &&
		(c.password == nil) == (other.password == nil)
}

// changesOfProfile returns the changes of a SetNetworkProfileRequest.
func changesOfProfile(payload json.RawMessage) ([]change, error) {
	request, err := ocpp21j.DecodeRequest[setnetworkprofile.Request](payload)
	if err != nil {
		return nil, fmt.Errorf(
			"credentials: SetNetworkProfileRequest: %w", err,
		)
	}

	slot := request.ConfigurationSlot().String()
	data := request.ConnectionData()

	profile, err := newProfile(
		slot, ocppsecurity.Profile(data.SecurityProfile().Value()),
	)
	if err != nil {
		return nil, err
	}

	if data.BasicAuthPassword() == nil {
		return []change{withoutPassword(slot), profile}, nil
	}

	password, err := newPassword(slot, data.BasicAuthPassword().Value())

	return []change{password, profile}, err
}

// withoutPassword returns the change of a network profile that has no password
// any more. The station stores the new data of a slot in place of the old
// (B09.FR.01).
func withoutPassword(slot string) change {
	var none ocppsecurity.KeyHash

	return change{slot: slot, password: &none, profile: nil}
}

func newPassword(slot, password string) (change, error) {
	hash, err := ocppsecurity.HashBasicAuthPassword(password)
	if err != nil {
		return change{}, fmt.Errorf("%w: %w", ErrInvalidValue, err)
	}

	return change{slot: slot, password: &hash, profile: nil}, nil
}

func newProfile(slot string, profile ocppsecurity.Profile) (change, error) {
	if !profile.IsValid() {
		return change{}, errProfile
	}

	return change{slot: slot, password: nil, profile: &profile}, nil
}

// newProfileText is newProfile for the value of a Variable. An integer has "no
// leading 0's" and "no plus sign" (Part 2, section 2.1.4).
func newProfileText(slot, text string) (change, error) {
	number, err := strconv.Atoi(text)
	if err != nil || strconv.Itoa(number) != text {
		return change{}, errProfile
	}

	return newProfile(slot, ocppsecurity.Profile(number))
}

// Answered returns the function that ends each change in store with the answer
// of the Charging Station. Call it with the Action and the message ID of the
// CALL that answer ends. For a signed CALL, that is the Action of the normal
// message in it, as for [Sending]:
//
//   - A CALLERROR, or SetNetworkProfile with Rejected or Failed: Store.Discard.
//   - SetVariables with Accepted for the password of SecurityCtrlr, and
//     SetNetworkProfile with Accepted: Store.Accept.
//   - SetVariables with Accepted for the password of a network profile:
//     Store.AcceptBasicAuthPassword.
//   - SetVariables with a status that refuses the value:
//     Store.DiscardBasicAuthPassword or Store.DiscardSecurityProfile.
//   - SetVariables with RebootRequired, or with Accepted for the security
//     profile of a network profile, and a response that breaks the spec: the
//     change stays open. The station uses a network profile only once it
//     connects with it, so the old credentials stay right until then.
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
		for _, end := range endsOf(store, action, answer) {
			err := end(ctx, identity, messageId)
			if err != nil {
				return fmt.Errorf("credentials: end the change: %w", err)
			}
		}

		return nil
	}
}

// endFunc is a method of Store that ends a change.
type endFunc func(
	ctx context.Context,
	identity ocpp21j.ChargingStationIdentity,
	messageId string,
) error

// endsOf returns the methods of store that end the changes with this answer.
// It returns none when there is no change, or when it stays open.
func endsOf(
	store Store,
	action ocpp21j.Action,
	answer ocpp21j.Message,
) []endFunc {
	if action != ocpp21j.ActionSetVariables &&
		action != ocpp21j.ActionSetNetworkProfile {
		return nil
	}

	result, ok := answer.(ocpp21j.CallResult)

	switch {
	case !ok:
		return []endFunc{store.Discard}
	case action == ocpp21j.ActionSetVariables:
		return endsOfVariables(store, result)
	default:
		return endsOfProfile(store, result)
	}
}

// endsOfVariables reads the result of each credential. A response that breaks
// the spec ends nothing: the caller of the CALL reports it.
func endsOfVariables(store Store, result ocpp21j.CallResult) []endFunc {
	response, err := ocpp21j.DecodeResponse[setvariables.Response](
		result.Payload(),
	)
	if err != nil {
		return nil
	}

	var ends []endFunc

	for _, one := range response.SetVariableResult() {
		end := endOfStatus(store, credentialOf(
			one.Component(), one.Variable(), one.AttributeType(),
		), one.AttributeStatus())
		if end != nil {
			ends = append(ends, end)
		}
	}

	return ends
}

func endOfStatus(
	store Store,
	set credential,
	status types.SetVariableStatusEnumType,
) endFunc {
	accepted := status == types.SetVariableStatusEnumTypeAccepted

	switch {
	case set.name == "" ||
		status == types.SetVariableStatusEnumTypeRebootRequired:
		return nil
	case accepted && set.slot == noSlot:
		return store.Accept
	case accepted && set.name == basicAuthPassword:
		return ofSlot(store.AcceptBasicAuthPassword, set.slot)
	case accepted:
		return nil
	case set.name == basicAuthPassword:
		return ofSlot(store.DiscardBasicAuthPassword, set.slot)
	default:
		return ofSlot(store.DiscardSecurityProfile, set.slot)
	}
}

// ofSlot returns end for one slot.
func ofSlot(
	end func(
		ctx context.Context,
		identity ocpp21j.ChargingStationIdentity,
		messageId, slot string,
	) error,
	slot string,
) endFunc {
	return func(
		ctx context.Context,
		identity ocpp21j.ChargingStationIdentity,
		messageId string,
	) error {
		return end(ctx, identity, messageId, slot)
	}
}

func endsOfProfile(store Store, result ocpp21j.CallResult) []endFunc {
	response, err := ocpp21j.DecodeResponse[setnetworkprofile.Response](
		result.Payload(),
	)

	switch {
	case err != nil:
		return nil
	case response.Status() == types.SetNetworkProfileStatusEnumTypeAccepted:
		return []endFunc{store.Accept}
	default:
		return []endFunc{store.Discard}
	}
}

// credential is a value that the station signs in with: basicAuthPassword or
// securityProfile, and the slot that holds it. The name is empty for another
// value.
type credential struct{ name, slot string }

// credentialOf returns the credential in a Variable. SecurityCtrlr holds a
// password for every network profile that has none (B09.FR.16). The instance of
// NetworkConfiguration is the configurationSlot. attributeType is Actual when
// it is absent. A Variable with an instance, one of an EVSE, and one of
// SecurityCtrlr with an instance are other values.
func credentialOf(
	component types.ComponentType,
	variable types.VariableType,
	attribute *types.AttributeEnumType,
) credential {
	other := credential{name: "", slot: noSlot}
	if attribute != nil && *attribute != types.AttributeEnumTypeActual ||
		component.Evse() != nil ||
		instanceOf(variable.Instance()) != noSlot {
		return other
	}

	slot := instanceOf(component.Instance())
	name := nameOf(variable)

	switch {
	case strings.EqualFold(component.Name().Value(), securityCtrlr):
		if name != basicAuthPassword || slot != noSlot {
			return other
		}
	case !strings.EqualFold(component.Name().Value(), networkConfiguration),
		slot == noSlot, name == "":
		return other
	default:
	}

	return credential{name: name, slot: slot}
}

// nameOf returns basicAuthPassword or securityProfile when the Variable has
// that name, and an empty string for another one.
func nameOf(variable types.VariableType) string {
	for _, name := range []string{basicAuthPassword, securityProfile} {
		if strings.EqualFold(variable.Name().Value(), name) {
			return name
		}
	}

	return ""
}

// instanceOf returns the text of the instance of a Component or a Variable. An
// empty string is no instance (B06.FR.15).
func instanceOf(instance *types.IdentifierString50) string {
	if instance == nil {
		return noSlot
	}

	return instance.Value()
}

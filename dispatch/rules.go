package dispatch

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"

	"github.com/evcorehq/ocpp21j"
)

const (
	// none and single are the numbers of items that the rules ask for.
	none   = 0
	single = 1
	// wholeStation is the EVSE ID of the whole Charging Station.
	wholeStation = 0
	// scheduleStart is the startPeriod of the first period of a schedule.
	scheduleStart = 0
)

// rule is a rule that the spec gives to the CSMS for a CALL that it sends, or
// for an answer to the Charging Station.
type rule[T any] struct {
	// broken reports whether the value breaks the rule.
	broken func(value T) bool
	// text names the field, says what the rule asks for, and gives its ID.
	text string
}

// faults returns an error that wraps [ErrInvalidCall] for each rule that value
// breaks.
func faults[T any](value T, rules []rule[T]) error {
	return faultsAs(ErrInvalidCall, value, rules)
}

// faultsAs returns the same as faults, with errors that wrap kind.
func faultsAs[T any](kind error, value T, rules []rule[T]) error {
	var errs []error

	for _, each := range rules {
		if each.broken(value) {
			errs = append(errs, fmt.Errorf("%w: %s", kind, each.text))
		}
	}

	return errors.Join(errs...)
}

// callCheck returns the faults of the payload of a CALL.
type callCheck func(payload json.RawMessage) error

// obeys returns the check of a request that must obey the rules.
func obeys[Q ocpp21j.RequestPayload](rules ...rule[Q]) callCheck {
	return checked(func(request Q) error {
		return faults(request, rules)
	})
}

// checked returns the check that decodes the payload and calls ask.
func checked[Q ocpp21j.RequestPayload](ask func(request Q) error) callCheck {
	return func(payload json.RawMessage) error {
		request, err := ocpp21j.DecodeRequest[Q](payload)
		if err != nil {
			return fmt.Errorf("%w: %w", ErrInvalidCall, err)
		}

		return ask(request)
	}
}

// checkCall returns [ErrInvalidCall] for a CALL that is no request of the CSMS,
// or that breaks a rule of the CSMS or of its fields.
func checkCall(call ocpp21j.Call) error {
	faultsOf, ok := callChecks()[call.Action()]
	if !ok {
		return fmt.Errorf("%w: the CSMS sends no %s", ErrInvalidCall,
			call.Action())
	}

	return faultsOf(call.Payload())
}

// callChecks returns the check of each Action that the CSMS sends.
func callChecks() map[ocpp21j.Action]callCheck {
	checks := map[ocpp21j.Action]callCheck{
		ocpp21j.ActionAdjustPeriodicEventStream: obeys(streamRateRules()...),
		ocpp21j.ActionCertificateSigned:         obeys(signedRules()...),
		ocpp21j.ActionClearChargingProfile:      obeys(clearingRules()...),
		ocpp21j.ActionClearDERControl:           obeys(clearControlRules()...),
		ocpp21j.ActionCustomerInformation:       obeys(customerRules()...),
		ocpp21j.ActionGetChargingProfiles:       obeys(profileQueryRules()...),
		ocpp21j.ActionGetDERControl:             obeys(getControlRules()...),
		ocpp21j.ActionGetLog:                    obeys(uploadRules()...),
		ocpp21j.ActionInstallCertificate:        obeys(installRules()...),
		ocpp21j.ActionPublishFirmware:           obeys(publishRules()...),
		ocpp21j.ActionRequestStartTransaction:   checked(checkStart),
		ocpp21j.ActionSendLocalList:             obeys(localListRules()...),
		ocpp21j.ActionSetChargingProfile:        checked(checkSetProfile),
		ocpp21j.ActionSetDERControl:             obeys(controlRules()...),
		ocpp21j.ActionSetVariableMonitoring:     obeys(streamRules()...),
		ocpp21j.ActionSetDisplayMessage:         obeys(displayRules()...),
		ocpp21j.ActionSetNetworkProfile:         obeys(networkRules()...),
		ocpp21j.ActionSetDefaultTariff:          obeys(defaultTariffRules()...),
		ocpp21j.ActionChangeTransactionTariff:   obeys(changedTariffRules()...),
		ocpp21j.ActionSetVariables:              obeys(variableRules()...),
		ocpp21j.ActionTriggerMessage:            obeys(triggerRules()...),
		ocpp21j.ActionUnpublishFirmware:         obeys(unpublishRules()...),
		ocpp21j.ActionUpdateFirmware:            obeys(firmwareRules()...),
		ocpp21j.ActionUpdateDynamicSchedule:     obeys(updateRules()...),
	}

	maps.Copy(checks, plainChecks())

	return checks
}

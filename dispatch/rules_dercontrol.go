package dispatch

import (
	"maps"
	"slices"

	"github.com/evcorehq/ocpp21messages/cleardercontrol"
	"github.com/evcorehq/ocpp21messages/getdercontrol"
	"github.com/evcorehq/ocpp21messages/setdercontrol"
	types "github.com/evcorehq/ocpp21types"
)

// notStandAlone is the fault of a CALL for the control PowerMonitoringMustTrip.
const notStandAlone = "controlType: must not be PowerMonitoringMustTrip, " +
	"which exists only as part of LimitMaxDischarge (errata 2026-09, item 2.30)"

// getControlRules are the rules for the CALL that reads DER controls.
func getControlRules() []rule[getdercontrol.Request] {
	return []rule[getdercontrol.Request]{{
		func(request getdercontrol.Request) bool {
			return isNotStandAlone(request.ControlType())
		},
		notStandAlone,
	}}
}

// clearControlRules are the rules for the CALL that clears DER controls.
func clearControlRules() []rule[cleardercontrol.Request] {
	return []rule[cleardercontrol.Request]{{
		func(request cleardercontrol.Request) bool {
			return isNotStandAlone(request.ControlType())
		},
		notStandAlone,
	}}
}

// isNotStandAlone reports whether the value is not a control of its own: "It
// cannot be defined stand-alone" (errata 2026-09, item 2.30).
func isNotStandAlone(controlType *types.DERControlEnumType) bool {
	return controlType != nil &&
		*controlType == types.DERControlEnumTypePowerMonitoringMustTrip
}

// controlRules are the rules for a DER control (use case R04).
func controlRules() []rule[setdercontrol.Request] {
	return append(timingRules(), []rule[setdercontrol.Request]{
		{
			hasWrongControl,
			"must have the control field of its controlType, and no other " +
				"(R04.FR.16)",
		},
		{
			func(request setdercontrol.Request) bool {
				limit := request.LimitMaxDischarge()

				return limit != nil && limit.PctMaxDischargePower() == nil
			},
			"limitMaxDischarge.pctMaxDischargePower: must be there " +
				"(errata 2026-09, item 2.28)",
		},
		{
			func(request setdercontrol.Request) bool {
				return isNotStandAlone(new(request.ControlType()))
			},
			notStandAlone,
		},
		{
			hasWrongParams,
			"reactivePowerParams: only for VoltVar (Datatypes, section 2.82)",
		},
		{
			func(request setdercontrol.Request) bool {
				units, isCurve := curveUnits()[request.ControlType()]

				return isCurve && !hasUnit(request.Curve(), units)
			},
			"curve: must be there with a yUnit that fits the controlType " +
				"(R04.FR.50 to R04.FR.55)",
		},
		{
			func(request setdercontrol.Request) bool {
				return request.ControlType() ==
					types.DERControlEnumTypeLimitMaxDischarge &&
					!isDischargeLimit(request.LimitMaxDischarge())
			},
			"limitMaxDischarge: must be there, and yUnit of its " +
				"powerMonitoringMustTrip must be Not_Applicable (R04.FR.56)",
		},
	}...)
}

// timingRules are the rules for the start and the duration of a DER control.
func timingRules() []rule[setdercontrol.Request] {
	return []rule[setdercontrol.Request]{
		{
			func(request setdercontrol.Request) bool {
				return request.IsDefault() &&
					(isScheduled(request) || hasScheduledTrip(request))
			},
			"isDefault: a default control must not have startTime or " +
				"duration (R04.FR.12)",
		},
		{
			func(request setdercontrol.Request) bool {
				return !request.IsDefault() && !isDefaultOnly(request) &&
					!isTimed(request)
			},
			"isDefault: a scheduled control must have startTime and duration " +
				"(errata 2026-09, item 6.2.64)",
		},
		{
			func(request setdercontrol.Request) bool {
				return !request.IsDefault() && isDefaultOnly(request)
			},
			"isDefault: must be true for EnterService and Gradients " +
				"(R04.FR.14)",
		},
	}
}

// curveUnits returns the units that the curve of a controlType can have on its
// y-axis (R04.FR.50 to R04.FR.55).
func curveUnits() map[types.DERControlEnumType][]types.DERUnitEnumType {
	active := []types.DERUnitEnumType{
		types.DERUnitEnumTypePctMaxW, types.DERUnitEnumTypePctWAvail,
	}
	reactive := []types.DERUnitEnumType{
		types.DERUnitEnumTypePctMaxVar, types.DERUnitEnumTypePctVarAvail,
	}
	noUnit := []types.DERUnitEnumType{types.DERUnitEnumTypeNotApplicable}

	return map[types.DERControlEnumType][]types.DERUnitEnumType{
		types.DERControlEnumTypeFreqWatt:   active,
		types.DERControlEnumTypeVoltWatt:   active,
		types.DERControlEnumTypeVoltVar:    reactive,
		types.DERControlEnumTypeWattVar:    reactive,
		types.DERControlEnumTypeWattPF:     noUnit,
		types.DERControlEnumTypeHFMustTrip: noUnit,
		types.DERControlEnumTypeHFMayTrip:  noUnit,
		types.DERControlEnumTypeHVMustTrip: noUnit,
		types.DERControlEnumTypeHVMomCess:  noUnit,
		types.DERControlEnumTypeHVMayTrip:  noUnit,
		types.DERControlEnumTypeLFMustTrip: noUnit,
		types.DERControlEnumTypeLVMustTrip: noUnit,
		types.DERControlEnumTypeLVMomCess:  noUnit,
		types.DERControlEnumTypeLVMayTrip:  noUnit,
	}
}

// hasUnit reports whether the curve is there with one of the units.
func hasUnit(curve *types.DERCurveType, units []types.DERUnitEnumType) bool {
	return curve != nil && slices.Contains(units, curve.YUnit())
}

// hasWrongParams reports whether a control that is not VoltVar has the
// parameters of VoltVar. The curve inside LimitMaxDischarge is never VoltVar.
func hasWrongParams(request setdercontrol.Request) bool {
	limit := request.LimitMaxDischarge()

	return hasReactiveParams(request.Curve()) &&
		request.ControlType() != types.DERControlEnumTypeVoltVar ||
		limit != nil && hasReactiveParams(limit.PowerMonitoringMustTrip())
}

// hasReactiveParams reports whether the curve is there with parameters for
// VoltVar.
func hasReactiveParams(curve *types.DERCurveType) bool {
	return curve != nil && curve.ReactivePowerParams() != nil
}

// isDischargeLimit reports whether the limit is there, and its curve has no
// unit.
func isDischargeLimit(limit *types.LimitMaxDischargeType) bool {
	if limit == nil {
		return false
	}

	curve := limit.PowerMonitoringMustTrip()

	return curve == nil ||
		curve.YUnit() == types.DERUnitEnumTypeNotApplicable
}

// timed is a DER control that can have a start and a duration.
type timed interface {
	StartTime() *types.DateTime
	Duration() *types.Decimal
}

// isScheduled reports whether a control of the request has a startTime or a
// duration. EnterService and Gradients have neither.
func isScheduled(request setdercontrol.Request) bool {
	return slices.ContainsFunc(controlTimes(request), func(given times) bool {
		return given.start || given.duration
	})
}

// hasScheduledTrip reports whether the curve inside LimitMaxDischarge has a
// startTime or a duration. It is part of the control, so R04.FR.12 covers it.
func hasScheduledTrip(request setdercontrol.Request) bool {
	limit := request.LimitMaxDischarge()
	if limit == nil {
		return false
	}

	given := timesOf(limit.PowerMonitoringMustTrip())

	return given.start || given.duration
}

// isDefaultOnly reports whether the control can only be a default one: "CSMS
// SHALL not send SetDERControlRequest that has isdefault = false for
// controlType = EnterService or Gradients" (R04.FR.14).
func isDefaultOnly(request setdercontrol.Request) bool {
	controlType := request.ControlType()

	return controlType == types.DERControlEnumTypeEnterService ||
		controlType == types.DERControlEnumTypeGradients
}

// isTimed reports whether a control of the request has a startTime and a
// duration: "Only absent when default is true". A request has one control
// (R04.FR.16).
func isTimed(request setdercontrol.Request) bool {
	return slices.ContainsFunc(controlTimes(request), func(given times) bool {
		return given.start && given.duration
	})
}

// times says which times a control has.
type times struct{ start, duration bool }

// controlTimes returns the times of each control that can have them.
func controlTimes(request setdercontrol.Request) []times {
	return []times{
		timesOf(request.Curve()),
		timesOf(request.FixedPFAbsorb()),
		timesOf(request.FixedPFInject()),
		timesOf(request.FixedVar()),
		timesOf(request.FreqDroop()),
		timesOf(request.LimitMaxDischarge()),
	}
}

// timesOf returns the times of a control. An absent one has none.
func timesOf[T timed](control *T) times {
	if control == nil {
		return times{start: false, duration: false}
	}

	return times{
		start:    (*control).StartTime() != nil,
		duration: (*control).Duration() != nil,
	}
}

// hasWrongControl reports whether the request lacks the control field of its
// controlType, or has the one of another type. The controls without a field of
// their own have a curve.
func hasWrongControl(request setdercontrol.Request) bool {
	const curve = "curve"

	present := map[types.DERControlEnumType]bool{
		types.DERControlEnumTypeEnterService:  request.EnterService() != nil,
		types.DERControlEnumTypeFixedPFAbsorb: request.FixedPFAbsorb() != nil,
		types.DERControlEnumTypeFixedPFInject: request.FixedPFInject() != nil,
		types.DERControlEnumTypeFixedVar:      request.FixedVar() != nil,
		types.DERControlEnumTypeFreqDroop:     request.FreqDroop() != nil,
		types.DERControlEnumTypeGradients:     request.Gradient() != nil,
		types.DERControlEnumTypeLimitMaxDischarge: request.
			LimitMaxDischarge() != nil,
		curve: request.Curve() != nil,
	}

	own := request.ControlType()
	if _, found := present[own]; !found {
		own = curve
	}

	hasOwn := present[own]

	delete(present, own)

	return !hasOwn ||
		slices.Contains(slices.Collect(maps.Values(present)), true)
}

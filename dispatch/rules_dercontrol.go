package dispatch

import (
	"github.com/evcorehq/ocpp21messages/setdercontrol"
	types "github.com/evcorehq/ocpp21types"
)

// controlRules are the rules for a DER control (use case R04).
func controlRules() []rule[setdercontrol.Request] {
	return []rule[setdercontrol.Request]{
		{
			func(request setdercontrol.Request) bool {
				return request.IsDefault() && isScheduled(request)
			},
			"isDefault: a default control must not have startTime or " +
				"duration (R04.FR.12)",
		},
		{
			func(request setdercontrol.Request) bool {
				controlType := request.ControlType()

				return !request.IsDefault() &&
					(controlType == types.DERControlEnumTypeEnterService ||
						controlType == types.DERControlEnumTypeGradients)
			},
			"isDefault: must be true for EnterService and Gradients " +
				"(R04.FR.14)",
		},
		{
			hasOtherControl,
			"must have only the control field of its controlType (R04.FR.16)",
		},
		{
			func(request setdercontrol.Request) bool {
				limit := request.LimitMaxDischarge()

				return limit != nil && limit.PctMaxDischargePower() == nil
			},
			"limitMaxDischarge.pctMaxDischargePower: must be there " +
				"(errata 2026-09, item 2.28)",
		},
	}
}

// timed is a DER control that can have a start and a duration.
type timed interface {
	StartTime() *types.DateTime
	Duration() *types.Decimal
}

// isScheduled reports whether a control of the request has a startTime or a
// duration. EnterService and Gradients have neither.
func isScheduled(request setdercontrol.Request) bool {
	return hasTime(request.Curve()) ||
		hasTime(request.FixedPFAbsorb()) ||
		hasTime(request.FixedPFInject()) ||
		hasTime(request.FixedVar()) ||
		hasTime(request.FreqDroop()) ||
		hasTime(request.LimitMaxDischarge())
}

// hasTime reports whether the control is there with a startTime or a duration.
func hasTime[T timed](control *T) bool {
	return control != nil &&
		((*control).StartTime() != nil || (*control).Duration() != nil)
}

// hasOtherControl reports whether the request has a control field that does not
// belong to its controlType. The controls without a field of their own have a
// curve.
func hasOtherControl(request setdercontrol.Request) bool {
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

	delete(present, own)

	for _, there := range present {
		if there {
			return true
		}
	}

	return false
}

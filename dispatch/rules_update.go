package dispatch

import (
	"slices"

	"github.com/evcorehq/ocpp21messages/pulldynamicscheduleupdate"
	"github.com/evcorehq/ocpp21messages/updatedynamicschedule"
	types "github.com/evcorehq/ocpp21types"
)

// valuesOf returns the limits and the setpoints of an update of a dynamic
// charging profile.
func valuesOf(update types.ChargingScheduleUpdateType) []phased {
	return []phased{
		{update.Limit(), update.LimitL2(), update.LimitL3()},
		{
			update.DischargeLimit(), update.DischargeLimitL2(),
			update.DischargeLimitL3(),
		},
		{update.Setpoint(), update.SetpointL2(), update.SetpointL3()},
		{
			update.SetpointReactive(), update.SetpointReactiveL2(),
			update.SetpointReactiveL3(),
		},
	}
}

// isSplitOnly reports whether a value of the update has a part for L2 or L3,
// and none for L1.
func isSplitOnly(update types.ChargingScheduleUpdateType) bool {
	return slices.ContainsFunc(valuesOf(update), splitOnly)
}

// updateRules are the rules for the values that the CSMS sends for a dynamic
// charging profile (use case K28).
func updateRules() []rule[updatedynamicschedule.Request] {
	return []rule[updatedynamicschedule.Request]{{
		func(request updatedynamicschedule.Request) bool {
			return isSplitOnly(request.ScheduleUpdate())
		},
		"scheduleUpdate: a value of L2 or L3 must not be set without the " +
			"field of L1 (V2X.07)",
	}}
}

// updateAnswer is a PullDynamicScheduleUpdateRequest with its answer.
type updateAnswer = answered[
	pulldynamicscheduleupdate.Request, pulldynamicscheduleupdate.Response,
]

// updateAnswerRules are the rules for the answer to a
// PullDynamicScheduleUpdateRequest.
func updateAnswerRules() []rule[updateAnswer] {
	return []rule[updateAnswer]{
		{
			func(done updateAnswer) bool {
				update := done.response.ScheduleUpdate()

				return done.response.Status() ==
					types.ChargingProfileStatusEnumTypeAccepted &&
					(update == nil ||
						!slices.ContainsFunc(valuesOf(*update), phased.any))
			},
			"scheduleUpdate: must have the limits or setpoints with status " +
				"Accepted (K28.FR.07)",
		},
		{
			func(done updateAnswer) bool {
				update := done.response.ScheduleUpdate()

				return update != nil && isSplitOnly(*update)
			},
			"scheduleUpdate: a value of L2 or L3 must not be set without " +
				"the field of L1 (V2X.07)",
		},
	}
}

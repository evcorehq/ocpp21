package dispatch

import (
	"errors"
	"slices"

	"github.com/evcorehq/ocpp21messages/requeststarttransaction"
	"github.com/evcorehq/ocpp21messages/setchargingprofile"
	types "github.com/evcorehq/ocpp21types"
)

const (
	purposeConstraints = types.
				ChargingProfilePurposeEnumTypeChargingStationExternalConstraints
	purposeGeneration = types.
				ChargingProfilePurposeEnumTypeLocalGeneration
	purposePriority = types.ChargingProfilePurposeEnumTypePriorityCharging
	purposeStation  = types.
			ChargingProfilePurposeEnumTypeChargingStationMaxProfile
	purposeTransaction = types.ChargingProfilePurposeEnumTypeTxProfile

	kindAbsolute  = types.ChargingProfileKindEnumTypeAbsolute
	kindDynamic   = types.ChargingProfileKindEnumTypeDynamic
	kindRecurring = types.ChargingProfileKindEnumTypeRecurring
	kindRelative  = types.ChargingProfileKindEnumTypeRelative
)

// checkSetProfile returns the faults of a SetChargingProfileRequest.
func checkSetProfile(request setchargingprofile.Request) error {
	return errors.Join(
		faults(request, setProfileRules()),
		checkProfile(request.ChargingProfile()),
	)
}

// checkStart returns the faults of the charging profile of a
// RequestStartTransactionRequest. The transaction has no transactionId yet.
func checkStart(request requeststarttransaction.Request) error {
	profile := request.ChargingProfile()
	if profile == nil {
		return nil
	}

	return errors.Join(
		faults(*profile, []rule[types.ChargingProfileType]{{
			func(profile types.ChargingProfileType) bool {
				return profile.TransactionId() != nil
			},
			"chargingProfile.transactionId: must not be set (F01.FR.11 and " +
				"F02.FR.19)",
		}}),
		checkProfile(*profile),
	)
}

// checkProfile returns the faults that a charging profile has in each message
// that carries one.
func checkProfile(profile types.ChargingProfileType) error {
	found := []error{faults(profile, slices.Concat(
		profileRules(), startRules(), dynamicRules(), priceRules(),
	))}

	for _, schedule := range profile.ChargingSchedule() {
		for _, each := range schedule.ChargingSchedulePeriod() {
			found = append(found, faults(
				period{profile: profile, fields: each},
				slices.Concat(periodRules(), modeRules(), frequencyRules()),
			))
		}
	}

	return errors.Join(found...)
}

// setProfileRules are the rules for the purpose of a profile that the CSMS
// sets, and for the EVSE and the transaction that it is for.
func setProfileRules() []rule[setchargingprofile.Request] {
	purpose := func(
		request setchargingprofile.Request,
	) types.ChargingProfilePurposeEnumType {
		return request.ChargingProfile().ChargingProfilePurpose()
	}
	named := func(request setchargingprofile.Request) bool {
		return request.ChargingProfile().TransactionId() != nil
	}

	return []rule[setchargingprofile.Request]{
		{
			func(request setchargingprofile.Request) bool {
				return purpose(request) == purposeConstraints
			},
			"chargingProfilePurpose: must not be " +
				"ChargingStationExternalConstraints (K01.FR.22)",
		},
		{
			func(request setchargingprofile.Request) bool {
				return purpose(request) == purposeGeneration
			},
			"chargingProfilePurpose: must not be LocalGeneration (K01.FR.63)",
		},
		{
			func(request setchargingprofile.Request) bool {
				return purpose(request) == purposeTransaction &&
					!named(request)
			},
			"transactionId: must be set for TxProfile (K01.FR.03)",
		},
		{
			func(request setchargingprofile.Request) bool {
				return purpose(request) != purposeTransaction && named(request)
			},
			"transactionId: must be set only for TxProfile (Datatypes 2.17)",
		},
		{
			func(request setchargingprofile.Request) bool {
				return purpose(request) == purposeTransaction &&
					isWholeStation(request)
			},
			"evseId: must be greater than 0 for TxProfile (K01.FR.16)",
		},
		{
			func(request setchargingprofile.Request) bool {
				return purpose(request) == purposeStation &&
					!isWholeStation(request)
			},
			"evseId: must be 0 for ChargingStationMaxProfile (K04.FR.03)",
		},
	}
}

// profileRules are the rules for the kind of a profile and for the order of its
// periods.
func profileRules() []rule[types.ChargingProfileType] {
	return []rule[types.ChargingProfileType]{
		{
			func(profile types.ChargingProfileType) bool {
				return profile.ChargingProfilePurpose() == purposeStation &&
					profile.ChargingProfileKind() == kindRelative
			},
			"chargingProfileKind: must not be Relative for " +
				"ChargingStationMaxProfile (K01.FR.38)",
		},
		{
			func(profile types.ChargingProfileType) bool {
				return profile.ChargingProfileKind() == kindRecurring &&
					profile.RecurrencyKind() == nil
			},
			"recurrencyKind: must be set for Recurring (K01.FR.60)",
		},
		{
			func(profile types.ChargingProfileType) bool {
				return profile.ChargingProfileKind() != kindRecurring &&
					profile.RecurrencyKind() != nil
			},
			"recurrencyKind: must be set only for Recurring (K01.FR.60)",
		},
		{
			hasSchedule(func(schedule types.ChargingScheduleType) bool {
				return slices.IndexFunc(
					schedule.ChargingSchedulePeriod(), isAtStart,
				) != none
			}),
			"startPeriod: must be 0 in the first period (K01.FR.31)",
		},
		{
			hasSchedule(isOutOfOrder),
			"chargingSchedulePeriod: must be in the order of startPeriod " +
				"(K01.FR.35)",
		},
		{
			func(profile types.ChargingProfileType) bool {
				return profile.ChargingProfilePurpose() == purposePriority &&
					hasSchedule(func(schedule types.ChargingScheduleType) bool {
						return schedule.Duration() != nil
					})(profile)
			},
			"duration: must not be set for PriorityCharging (K01.FR.73)",
		},
	}
}

// startRules are the rules for startSchedule, which depend on the kind of the
// profile.
func startRules() []rule[types.ChargingProfileType] {
	starts := func(schedule types.ChargingScheduleType) bool {
		return schedule.StartSchedule() != nil
	}
	waits := func(schedule types.ChargingScheduleType) bool {
		return schedule.StartSchedule() == nil
	}

	return []rule[types.ChargingProfileType]{
		{
			func(profile types.ChargingProfileType) bool {
				kind := profile.ChargingProfileKind()

				return (kind == kindAbsolute || kind == kindRecurring) &&
					hasSchedule(waits)(profile)
			},
			"startSchedule: must be set for Absolute and Recurring " +
				"(K01.FR.40)",
		},
		{
			func(profile types.ChargingProfileType) bool {
				return profile.ChargingProfileKind() == kindRelative &&
					hasSchedule(starts)(profile)
			},
			"startSchedule: must not be set for Relative (K01.FR.41)",
		},
	}
}

// dynamicRules are the rules for a profile that the CSMS updates while it is
// active (use case K28).
func dynamicRules() []rule[types.ChargingProfileType] {
	return []rule[types.ChargingProfileType]{
		{
			func(profile types.ChargingProfileType) bool {
				return profile.ChargingProfileKind() == kindDynamic &&
					(len(profile.ChargingSchedule()) > single ||
						hasSchedule(hasMorePeriods)(profile))
			},
			"chargingSchedule: must be one schedule with one period for " +
				"Dynamic (K28.FR.01)",
		},
		{
			func(profile types.ChargingProfileType) bool {
				return profile.ChargingProfileKind() != kindDynamic &&
					(profile.DynUpdateInterval() != nil ||
						profile.DynUpdateTime() != nil)
			},
			"dynUpdateInterval and dynUpdateTime: must be set only for " +
				"Dynamic (K28.FR.04 and K01.FR.122)",
		},
	}
}

// hasSchedule returns whether a schedule of the profile is as asked.
func hasSchedule(
	is func(schedule types.ChargingScheduleType) bool,
) func(profile types.ChargingProfileType) bool {
	return func(profile types.ChargingProfileType) bool {
		return slices.ContainsFunc(profile.ChargingSchedule(), is)
	}
}

// hasMorePeriods reports whether the schedule has more than one period.
func hasMorePeriods(schedule types.ChargingScheduleType) bool {
	return len(schedule.ChargingSchedulePeriod()) > single
}

// isOutOfOrder reports whether a period does not start after the one before it.
func isOutOfOrder(schedule types.ChargingScheduleType) bool {
	var before *types.ChargingSchedulePeriodType

	for _, next := range schedule.ChargingSchedulePeriod() {
		if before != nil &&
			next.StartPeriod().Value() <= before.StartPeriod().Value() {
			return true
		}

		before = &next
	}

	return false
}

// isWholeStation reports whether the profile is for the whole Charging Station:
// EVSE 0.
func isWholeStation(request setchargingprofile.Request) bool {
	return request.EvseId().Value() == wholeStation
}

// isAtStart reports whether the period starts with its schedule.
func isAtStart(period types.ChargingSchedulePeriodType) bool {
	return period.StartPeriod().Value() == scheduleStart
}

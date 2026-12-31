package dispatch

import (
	types "github.com/evcorehq/ocpp21types"
)

const (
	modeIdle           = types.OperationModeEnumTypeIdle
	modeChargingOnly   = types.OperationModeEnumTypeChargingOnly
	modeCentral        = types.OperationModeEnumTypeCentralSetpoint
	modeExternal       = types.OperationModeEnumTypeExternalSetpoint
	modeExternalLimits = types.OperationModeEnumTypeExternalLimits
	modeCentralFreq    = types.OperationModeEnumTypeCentralFrequency
	modeLocalFreq      = types.OperationModeEnumTypeLocalFrequency
	modeLocalLoad      = types.OperationModeEnumTypeLocalLoadBalancing
)

// period is a ChargingSchedulePeriodType with the profile that it is in.
type period struct {
	profile types.ChargingProfileType
	fields  types.ChargingSchedulePeriodType
}

// mode returns the operation mode of the period: "When absent defaults to
// ChargingOnly" (Datatypes, section 2.18).
func (p period) mode() types.OperationModeEnumType {
	if mode := p.fields.OperationMode(); mode != nil {
		return *mode
	}

	return modeChargingOnly
}

// phased is a limit or a setpoint: of phase L1 or of all phases, of L2, and of
// L3.
type phased struct {
	base, second, third *types.Decimal
}

func (p period) limit() phased {
	return phased{
		p.fields.Limit(), p.fields.LimitL2(), p.fields.LimitL3(),
	}
}

func (p period) dischargeLimit() phased {
	return phased{
		p.fields.DischargeLimit(), p.fields.DischargeLimitL2(),
		p.fields.DischargeLimitL3(),
	}
}

func (p period) setpoint() phased {
	return phased{
		p.fields.Setpoint(), p.fields.SetpointL2(), p.fields.SetpointL3(),
	}
}

func (p period) setpointReactive() phased {
	return phased{
		p.fields.SetpointReactive(), p.fields.SetpointReactiveL2(),
		p.fields.SetpointReactiveL3(),
	}
}

// split reports whether the value has a part for L2 or L3.
func (p phased) split() bool {
	return p.second != nil || p.third != nil
}

// any reports whether the value has a part.
func (p phased) any() bool {
	return p.base != nil || p.split()
}

// periodRules are the rules for the phases, the range and the sleep of a
// period.
func periodRules() []rule[period] {
	return []rule[period]{
		{
			func(value period) bool {
				return value.limit().split() && value.profile.
					ChargingProfilePurpose() != purposeTransaction
			},
			"limit_L2 and limit_L3: must be set only for TxProfile " +
				"(K01.FR.143)",
		},
		{
			func(value period) bool {
				return value.profile.ChargingProfilePurpose() !=
					purposeTransaction && (value.dischargeLimit().split() ||
					value.setpoint().split() ||
					value.setpointReactive().split())
			},
			"dischargeLimit, setpoint and setpointReactive of L2 and L3: " +
				"must be set only for TxProfile (V2X.09)",
		},
		{
			func(value period) bool {
				return splitOnly(value.limit())
			},
			"limit_L2 and limit_L3: must not be set without limit " +
				"(K01.FR.145)",
		},
		{
			func(value period) bool {
				return splitOnly(value.dischargeLimit()) ||
					splitOnly(value.setpoint()) ||
					splitOnly(value.setpointReactive())
			},
			"dischargeLimit, setpoint and setpointReactive of L2 and L3: " +
				"must not be set without the field of L1 (V2X.07)",
		},
		{
			isOutOfRange,
			"setpoint: must be from dischargeLimit to limit (V2X.05)",
		},
		{
			func(value period) bool {
				sleep := value.fields.EvseSleep()

				return sleep != nil && *sleep && value.mode() != modeIdle
			},
			"evseSleep: must be true only for operationMode Idle " +
				"(K01.FR.126)",
		},
	}
}

// splitOnly reports whether the value has a part for L2 or L3, and none for L1.
func splitOnly(value phased) bool {
	return value.split() && value.base == nil
}

// isOutOfRange reports whether a setpoint is above the limit or below the
// dischargeLimit of its phase (V2X.05 and V2X.06).
func isOutOfRange(value period) bool {
	limit, discharge := value.limit(), value.dischargeLimit()
	setpoint := value.setpoint()

	return isLess(limit.base, setpoint.base) ||
		isLess(limit.second, setpoint.second) ||
		isLess(limit.third, setpoint.third) ||
		isLess(setpoint.base, discharge.base) ||
		isLess(setpoint.second, discharge.second) ||
		isLess(setpoint.third, discharge.third)
}

// isLess reports whether both decimals are there and first is the smaller one.
func isLess(first, second *types.Decimal) bool {
	return first != nil && second != nil && first.Compare(*second) < none
}

// modeRules are the rules for the operation mode of a period: the table "Limits
// and setpoints per operation mode" (section Q 2.2, errata 2026-09, item 2.19)
// and the use cases of the modes.
func modeRules() []rule[period] {
	return []rule[period]{
		{
			isForbiddenMode,
			"operationMode: must be ChargingOnly for PriorityCharging and " +
				"ChargingStationMaxProfile (K01.FR.111)",
		},
		{
			func(value period) bool {
				return value.mode() == modeChargingOnly &&
					(value.limit().base == nil ||
						value.dischargeLimit().any() || hasSetpoint(value))
			},
			"operationMode: ChargingOnly must have limit, and no " +
				"dischargeLimit, setpoint or setpointReactive (Q 2.2)",
		},
		{
			func(value period) bool {
				return value.mode() == modeCentral &&
					value.setpoint().base == nil
			},
			"setpoint: must be set for CentralSetpoint (Q03.FR.02)",
		},
		{
			func(value period) bool {
				return hasOwnSetpoint(value.mode()) && hasSetpoint(value)
			},
			"operationMode: ExternalLimits and LocalLoadBalancing must have " +
				"no setpoint and no setpointReactive (Q 2.2)",
		},
		{
			// Section Q says that "the setpoint parameter will be empty", but
			// the mandatory test case TC_Q_111 sends one, and no requirement
			// forbids it.
			func(value period) bool {
				return value.mode() == modeExternal &&
					value.setpointReactive().any()
			},
			"operationMode: ExternalSetpoint must have no setpointReactive " +
				"(Q 2.2)",
		},
		{
			func(value period) bool {
				return value.mode() == modeIdle && hasValue(value)
			},
			"operationMode: Idle must have no limit, dischargeLimit, " +
				"setpoint or setpointReactive (Q10.FR.01)",
		},
	}
}

// frequencyRules are the rules for the two modes that support the frequency of
// the grid (use cases Q07 and Q08).
func frequencyRules() []rule[period] {
	return []rule[period]{
		{
			func(value period) bool {
				return value.mode() == modeLocalFreq && hasValue(value)
			},
			"operationMode: LocalFrequency must have no limit, " +
				"dischargeLimit, setpoint or setpointReactive (Q08.FR.01)",
		},
		{
			func(value period) bool {
				return value.mode() == modeLocalFreq &&
					value.fields.V2xBaseline() == nil
			},
			"v2xBaseline: must be set for LocalFrequency (Q08.FR.02)",
		},
		{
			func(value period) bool {
				return value.mode() == modeCentralFreq &&
					(value.setpoint().base == nil || value.profile.
						ChargingProfileKind() != kindDynamic)
			},
			"operationMode: CentralFrequency must have a setpoint in a " +
				"Dynamic profile (Q07.FR.02)",
		},
		{
			func(value period) bool {
				return value.mode() == modeCentralFreq &&
					(value.limit().any() || value.dischargeLimit().any())
			},
			"operationMode: CentralFrequency must have no limit and no " +
				"dischargeLimit (Q07.FR.03)",
		},
		{
			func(value period) bool {
				return value.mode() == modeCentralFreq &&
					value.setpointReactive().any()
			},
			"operationMode: CentralFrequency must have no setpointReactive " +
				"(Q 2.2)",
		},
	}
}

// hasOwnSetpoint reports whether the setpoint of the mode does not come from a
// charging profile.
func hasOwnSetpoint(mode types.OperationModeEnumType) bool {
	return mode == modeExternalLimits || mode == modeLocalLoad
}

// hasSetpoint reports whether the period has a setpoint, active or reactive.
func hasSetpoint(value period) bool {
	return value.setpoint().any() || value.setpointReactive().any()
}

// hasValue reports whether the period has a limit or a setpoint.
func hasValue(value period) bool {
	return value.limit().any() || value.dischargeLimit().any() ||
		hasSetpoint(value)
}

// isForbiddenMode reports whether the period has another mode than ChargingOnly
// in a profile that may have no other.
func isForbiddenMode(value period) bool {
	purpose := value.profile.ChargingProfilePurpose()

	return value.mode() != modeChargingOnly &&
		(purpose == purposePriority || purpose == purposeStation)
}

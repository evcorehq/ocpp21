package chargingstation

import (
	"cmp"
	"errors"
	"fmt"
	"maps"
	"slices"
	"time"

	"github.com/evcorehq/ocpp21j"
	"github.com/evcorehq/ocpp21messages/bootnotification"
	"github.com/evcorehq/ocpp21messages/metervalues"
	"github.com/evcorehq/ocpp21messages/statusnotification"
	types "github.com/evcorehq/ocpp21types"
)

// ErrInvalidRegistrationStatus is returned by [ChargingStation.Boot] when the
// registration status is not a value of RegistrationStatusEnumType.
var ErrInvalidRegistrationStatus = errors.New(
	"chargingstation: invalid registration status",
)

// StatusReport is a StatusNotificationRequest with the time the CSMS received
// it.
type StatusReport struct {
	// Request is what the Charging Station sent.
	Request statusnotification.Request
	// ReceivedAt is when the CSMS received it.
	ReceivedAt time.Time
}

// connector names a connector: its EVSE, and its number within the EVSE.
type connector struct {
	evseId      int32
	connectorId int32
}

// ChargingStation is the Charging Station aggregate: one Charging Station, as
// the CSMS knows it. It is a value: each change returns a new
// ChargingStation and leaves the one it is called on unchanged.
//
// The zero value is a Charging Station with the empty identity that has
// never booted. Build one with [New].
type ChargingStation struct {
	identity     ocpp21j.ChargingStationIdentity
	registration types.RegistrationStatusEnumType
	boot         *bootnotification.Request
	triggered    []ocpp21j.Action
	statuses     map[connector]StatusReport
	meterValues  map[int32]metervalues.Request
}

// New returns a Charging Station with the given identity that has not sent a
// BootNotificationRequest yet.
func New(identity ocpp21j.ChargingStationIdentity) ChargingStation {
	return ChargingStation{
		identity:     identity,
		registration: "",
		boot:         nil,
		triggered:    nil,
		statuses:     nil,
		meterValues:  nil,
	}
}

// Identity returns the Charging Station identity (Part 4, section 3.1.1).
func (c ChargingStation) Identity() ocpp21j.ChargingStationIdentity {
	return c.identity
}

// LastBoot returns the last BootNotificationRequest, whatever status the CSMS
// answered, and false before the first one.
func (c ChargingStation) LastBoot() (bootnotification.Request, bool) {
	if c.boot == nil {
		return bootnotification.Request{}, false
	}

	return *c.boot, true
}

// RegistrationStatus returns the registration status that the CSMS answered
// to the last BootNotificationRequest. It is empty before the first boot.
func (c ChargingStation) RegistrationStatus() types.RegistrationStatusEnumType {
	return c.registration
}

// Boot returns the Charging Station after a BootNotificationRequest and the
// registration status that the CSMS answered (use cases B01 to B03). The
// status comes from the Decider of the CSMS, or from the spec fallback; the
// aggregate does not choose it. On an error, Boot returns c unchanged.
func (c ChargingStation) Boot(
	request bootnotification.Request,
	status types.RegistrationStatusEnumType,
) (ChargingStation, error) {
	if !status.IsValid() {
		return c, fmt.Errorf(
			"%w: %q", ErrInvalidRegistrationStatus, string(status),
		)
	}

	c.boot = &request
	c.registration = status
	c.triggered = nil

	return c, nil
}

// Trigger returns the Charging Station after the CSMS asked it for a message:
// action is the Action of the message that a TriggerMessageRequest, a
// GetBaseReportRequest or a GetReportRequest asks for. It matters only while
// the registration status is Pending; otherwise Trigger returns c unchanged.
func (c ChargingStation) Trigger(action ocpp21j.Action) ChargingStation {
	if c.registration != types.RegistrationStatusEnumTypePending ||
		slices.Contains(c.triggered, action) {
		return c
	}

	c.triggered = append(slices.Clone(c.triggered), action)

	return c
}

// Triggered returns the Actions that the CSMS asked for since the Charging
// Station got the status Pending.
func (c ChargingStation) Triggered() []ocpp21j.Action {
	return slices.Clone(c.triggered)
}

// MaySend reports whether the Charging Station may send a CALL with the
// Action. After a BootNotificationResponse whose status is not Accepted, the
// CSMS SHALL answer CALLERROR SecurityError to any other CALL than a
// BootNotificationRequest. In status Pending, it also takes the messages it
// asked for (B01.FR.10, B02.FR.09, B03.FR.07).
//
// A Charging Station that the CSMS has never answered may send, because these
// requirements start with the BootNotificationResponse. A message counts as
// asked for until the next BootNotificationResponse.
func (c ChargingStation) MaySend(action ocpp21j.Action) bool {
	return c.registration == "" ||
		c.registration == types.RegistrationStatusEnumTypeAccepted ||
		action == ocpp21j.ActionBootNotification ||
		slices.Contains(c.triggered, action)
}

// MayReceive reports whether the CSMS may send the Charging Station a CALL
// with the Action. After it answered Rejected to the last
// BootNotificationRequest, the CSMS SHALL NOT initiate any messages
// (B03.FR.03). In status Pending, it SHALL first accept the Charging Station
// before it starts or stops a transaction (B02.FR.05).
func (c ChargingStation) MayReceive(action ocpp21j.Action) bool {
	//nolint:exhaustive // Every other status allows every CALL.
	switch c.registration {
	case types.RegistrationStatusEnumTypeRejected:
		return false
	case types.RegistrationStatusEnumTypePending:
		return action != ocpp21j.ActionRequestStartTransaction &&
			action != ocpp21j.ActionRequestStopTransaction
	default:
		return true
	}
}

// ReportStatus returns the Charging Station after a StatusNotificationRequest
// that the CSMS received at receivedAt. It keeps the last status of each
// connector. A report whose timestamp is older than that of the kept one, for
// example from an offline queue, does not replace it.
func (c ChargingStation) ReportStatus(
	request statusnotification.Request,
	receivedAt time.Time,
) ChargingStation {
	key := connector{
		evseId:      request.EvseId().Value(),
		connectorId: request.ConnectorId().Value(),
	}

	kept, found := c.statuses[key]
	if found && request.Timestamp().Value().Before(
		kept.Request.Timestamp().Value(),
	) {
		return c
	}

	c.statuses = withEntry(c.statuses, key, StatusReport{
		Request: request, ReceivedAt: receivedAt,
	})

	return c
}

// Statuses returns the last status report of each connector, ordered by EVSE
// and connector.
func (c ChargingStation) Statuses() []StatusReport {
	return inOrder(c.statuses, func(a, b connector) int {
		return cmp.Or(
			cmp.Compare(a.evseId, b.evseId),
			cmp.Compare(a.connectorId, b.connectorId),
		)
	})
}

// RecordMeterValues returns the Charging Station after a MeterValuesRequest,
// which carries meter values outside a transaction (use case J01). It keeps
// the newest request of each EVSE; EVSE 0 is the main power meter. A request
// that is older than the kept one does not replace it.
func (c ChargingStation) RecordMeterValues(
	request metervalues.Request,
) ChargingStation {
	evseId := request.EvseId().Value()

	kept, found := c.meterValues[evseId]
	if found && newest(request).Before(newest(kept)) {
		return c
	}

	c.meterValues = withEntry(c.meterValues, evseId, request)

	return c
}

// MeterValues returns the newest MeterValuesRequest of each EVSE, ordered by
// EVSE.
func (c ChargingStation) MeterValues() []metervalues.Request {
	return inOrder(c.meterValues, cmp.Compare[int32])
}

// newest returns the time of the newest meter value of the request.
func newest(request metervalues.Request) time.Time {
	var last time.Time

	for _, value := range request.MeterValue() {
		if at := value.Timestamp().Value(); at.After(last) {
			last = at
		}
	}

	return last
}

// withEntry returns a copy of entries with key set to value, so a
// ChargingStation never shares a changed map with an older copy of itself.
func withEntry[K comparable, V any](
	entries map[K]V,
	key K,
	value V,
) map[K]V {
	changed := maps.Clone(entries)
	if changed == nil {
		changed = make(map[K]V)
	}

	changed[key] = value

	return changed
}

// inOrder returns the values of entries in the order of their keys.
func inOrder[K comparable, V any](
	entries map[K]V,
	compare func(a, b K) int,
) []V {
	keys := slices.SortedFunc(maps.Keys(entries), compare)
	values := make([]V, len(keys))

	for index, key := range keys {
		values[index] = entries[key]
	}

	return values
}

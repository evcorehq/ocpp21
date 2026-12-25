//go:build !functional && !integration

package chargingstation_test

import (
	"encoding/json"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/evcorehq/ocpp21/chargingstation"
	"github.com/evcorehq/ocpp21j"
	"github.com/evcorehq/ocpp21messages/bootnotification"
	"github.com/evcorehq/ocpp21messages/metervalues"
	"github.com/evcorehq/ocpp21messages/statusnotification"
	types "github.com/evcorehq/ocpp21types"
)

const (
	early = "2026-12-25T10:00:00Z"
	late  = "2026-12-25T11:00:00Z"
	// The EVSEs of the tests. EVSE 0 is the grid connection.
	grid, first, second = "0", "1", "2"
)

//nolint:ireturn // Q is a type parameter, not an interface.
func request[Q ocpp21j.RequestPayload](t *testing.T, text string) Q {
	t.Helper()

	decoded, err := ocpp21j.DecodeRequest[Q](json.RawMessage(text))
	if err != nil {
		t.Fatalf("%s: %v", text, err)
	}

	return decoded
}

func boot(
	t *testing.T,
	station chargingstation.ChargingStation,
	status types.RegistrationStatusEnumType,
) chargingstation.ChargingStation {
	t.Helper()

	booted, err := station.Boot(request[bootnotification.Request](t,
		`{"reason":"PowerUp","chargingStation":`+
			`{"model":"M1","vendorName":"V1"}}`), status)
	if err != nil {
		t.Fatal(err)
	}

	return booted
}

func TestChargingStation_Boot(t *testing.T) {
	t.Parallel()

	station := chargingstation.New(ocpp21j.ChargingStationIdentity{})
	if _, booted := station.LastBoot(); booted {
		t.Error("a new station has booted")
	}

	booted := boot(t, station, types.RegistrationStatusEnumTypeAccepted)

	last, found := booted.LastBoot()
	if !found || last.ChargingStation().Model().Value() != "M1" ||
		booted.RegistrationStatus() != "Accepted" {
		t.Errorf("got %v, %s", last, booted.RegistrationStatus())
	}

	_, err := booted.Boot(last, "Maybe")
	if !errors.Is(err, chargingstation.ErrInvalidRegistrationStatus) {
		t.Errorf("got %v, want ErrInvalidRegistrationStatus", err)
	}
}

// B01.FR.10, B02.FR.09 and B03.FR.07.
func TestChargingStation_MaySend(t *testing.T) {
	t.Parallel()

	const report = ocpp21j.ActionNotifyReport

	station := chargingstation.New(ocpp21j.ChargingStationIdentity{})
	pending := boot(t, station, types.RegistrationStatusEnumTypePending)
	rejected := boot(t, station, types.RegistrationStatusEnumTypeRejected)
	asked := pending.Trigger(report).Trigger(report)

	for name, test := range map[string]struct {
		station chargingstation.ChargingStation
		action  ocpp21j.Action
		want    bool
	}{
		"never booted": {station, report, true},
		"accepted": {
			boot(t, asked, types.RegistrationStatusEnumTypeAccepted), report,
			true,
		},
		"pending":          {pending, report, false},
		"pending, boot":    {pending, ocpp21j.ActionBootNotification, true},
		"asked for":        {asked, report, true},
		"asked for other":  {asked, ocpp21j.ActionHeartbeat, false},
		"pending again":    {boot(t, asked, "Pending"), report, false},
		"rejected":         {rejected, report, false},
		"rejected, asked":  {rejected.Trigger(report), report, false},
		"rejected, reboot": {rejected, ocpp21j.ActionBootNotification, true},
	} {
		if got := test.station.MaySend(test.action); got != test.want {
			t.Errorf("%s: got %t, want %t", name, got, test.want)
		}
	}

	if got := asked.Triggered(); !slices.Equal(got, []ocpp21j.Action{report}) {
		t.Errorf("Triggered() = %v", got)
	}
}

// B02.FR.05 and B03.FR.03.
func TestChargingStation_MayReceive(t *testing.T) {
	t.Parallel()

	const (
		trigger = ocpp21j.ActionTriggerMessage
		start   = ocpp21j.ActionRequestStartTransaction
		stop    = ocpp21j.ActionRequestStopTransaction
	)

	station := chargingstation.New(ocpp21j.ChargingStationIdentity{})
	pending := boot(t, station, types.RegistrationStatusEnumTypePending)
	rejected := boot(t, station, types.RegistrationStatusEnumTypeRejected)
	accepted := boot(t, rejected, types.RegistrationStatusEnumTypeAccepted)

	for name, test := range map[string]struct {
		station chargingstation.ChargingStation
		action  ocpp21j.Action
		want    bool
	}{
		"never booted":   {station, start, true},
		"accepted":       {accepted, start, true},
		"pending":        {pending, trigger, true},
		"pending, start": {pending, start, false},
		"pending, stop":  {pending, stop, false},
		"rejected":       {rejected, trigger, false},
	} {
		if got := test.station.MayReceive(test.action); got != test.want {
			t.Errorf("%s: got %t, want %t", name, got, test.want)
		}
	}
}

func status(t *testing.T, at, evse, value string) statusnotification.Request {
	t.Helper()

	return request[statusnotification.Request](t, `{"timestamp":"`+at+
		`","connectorStatus":"`+value+`","evseId":`+evse+`,"connectorId":1}`)
}

func TestChargingStation_ReportStatus(t *testing.T) {
	t.Parallel()

	station := chargingstation.New(ocpp21j.ChargingStationIdentity{}).
		ReportStatus(status(t, late, second, "Occupied"), time.Now()).
		ReportStatus(status(t, early, first, "Available"), time.Now()).
		ReportStatus(status(t, early, second, "Faulted"), time.Now()).
		ReportStatus(status(t, late, first, "Reserved"), time.Now())

	reports := station.Statuses()

	got := make([]string, len(reports))
	for index, report := range reports {
		got[index] = string(report.Request.ConnectorStatus())
	}

	if want := []string{"Reserved", "Occupied"}; !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func meter(t *testing.T, at, evse string) metervalues.Request {
	t.Helper()

	return request[metervalues.Request](t, `{"evseId":`+evse+
		`,"meterValue":[{"timestamp":"`+at+`","sampledValue":[{"value":1}]}]}`)
}

func TestChargingStation_RecordMeterValues(t *testing.T) {
	t.Parallel()

	const gap = " "

	station := chargingstation.New(ocpp21j.ChargingStationIdentity{}).
		RecordMeterValues(meter(t, late, first)).
		RecordMeterValues(meter(t, early, first)).
		RecordMeterValues(meter(t, early, grid))

	var got []string

	for _, kept := range station.MeterValues() {
		for _, value := range kept.MeterValue() {
			got = append(got, kept.EvseId().String()+gap+
				value.Timestamp().String())
		}
	}

	want := []string{grid + gap + early, first + gap + late}
	if !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

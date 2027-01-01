//go:build !unit && !integration

package dispatch_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/evcorehq/ocpp21/dispatch"
	"github.com/evcorehq/ocpp21/internal/testutil"
	"github.com/evcorehq/ocpp21/memstore"
	"github.com/evcorehq/ocpp21j"
	"github.com/evcorehq/ocpp21messages/bootnotification"
)

// slowDecider answers a BootNotification after a pause: it moves the clock.
type slowDecider struct {
	csms

	clock *time.Time
}

func (s slowDecider) BootNotification(
	ctx context.Context,
	identity ocpp21j.ChargingStationIdentity,
	request bootnotification.Request,
) (bootnotification.Response, error) {
	*s.clock = s.clock.Add(time.Minute)

	return s.csms.BootNotification(ctx, identity, request)
}

// The event and the status tell when the message arrived. currentTime is the
// time after the answer of the Decider, because the Charging Station sets its
// clock with it.
func TestDispatcher_ReceivedAt(t *testing.T) {
	t.Parallel()

	received := time.UnixMilli(now)
	current := received.Add(time.Minute)
	store := memstore.New()
	dispatcher := dispatch.New(dispatch.Config{
		Store: store,
		Decider: slowDecider{csms: csms{
			ocpp21j.ActionBootNotification: booted(bootAccepted),
		}, clock: &current},
		Now:        func() time.Time { return current },
		ReceivedAt: received,
	})

	fix := fixture{dispatcher: dispatcher, store: store}

	got, err := fix.handle(
		t, ocpp21j.ActionBootNotification, bootRequest,
	)
	testutil.NoError(t, err)

	if !strings.Contains(got, current.UTC().Format(time.RFC3339)) {
		t.Errorf("got %s, want the current time", got)
	}

	first := store.Events()[0] //nolint:revive // the first event
	if !first.ReceivedAt.Equal(received) {
		t.Errorf("event at %s, want %s", first.ReceivedAt, received)
	}

	fix.expect(t, ocpp21j.ActionStatusNotification, statusRequest, empty)

	station, err := store.ChargingStation(
		t.Context(), testutil.Identity(t, stationId),
	)
	testutil.NoError(t, err)

	status := station.Statuses()[0] //nolint:revive // the only status
	if !status.ReceivedAt.Equal(received) {
		t.Errorf("status at %s, want %s", status.ReceivedAt, received)
	}
}

// timedDecider keeps the time that its context leaves for the answer.
type timedDecider struct {
	csms

	left chan<- time.Duration
}

func (d timedDecider) BootNotification(
	ctx context.Context,
	_ ocpp21j.ChargingStationIdentity,
	_ bootnotification.Request,
) (bootnotification.Response, error) {
	deadline, _ := ctx.Deadline()
	d.left <- time.Until(deadline)

	return bootnotification.Response{}, errBroken
}

// The Decider has DeciderTimeout for an answer.
func TestDispatcher_DeciderTimeout(t *testing.T) {
	t.Parallel()

	const margin = 5 * time.Second

	left := make(chan time.Duration, oneEvent)
	fix := newFixture(timedDecider{csms: nil, left: left})

	_, err := fix.handle(t, ocpp21j.ActionBootNotification, bootRequest)
	if !errors.Is(err, errBroken) {
		t.Fatalf("got %v, want the fault of the Decider", err)
	}

	got := <-left
	if got > dispatch.DeciderTimeout || got < dispatch.DeciderTimeout-margin {
		t.Errorf("the Decider has %v, want %v", got, dispatch.DeciderTimeout)
	}
}

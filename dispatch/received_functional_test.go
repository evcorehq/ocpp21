//go:build !unit && !integration

package dispatch_test

import (
	"context"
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

// The event tells when the message arrived. currentTime is the time after the
// answer of the Decider, because the Charging Station sets its clock with it.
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

	got, err := fixture{dispatcher: dispatcher, store: store}.handle(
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
}

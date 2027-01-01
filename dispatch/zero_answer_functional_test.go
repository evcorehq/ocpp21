//go:build !unit && !integration

package dispatch_test

import (
	"context"
	"testing"

	"github.com/evcorehq/ocpp21j"
	"github.com/evcorehq/ocpp21messages/bootnotification"
	"github.com/evcorehq/ocpp21messages/signcertificate"
)

// emptyAnswers is a CSMS that returns an answer without a status and no error.
type emptyAnswers struct{ csms }

func (emptyAnswers) BootNotification(
	context.Context, ocpp21j.ChargingStationIdentity,
	bootnotification.Request,
) (bootnotification.Response, error) {
	return bootnotification.Response{}, nil
}

func (emptyAnswers) SignCertificate(
	context.Context, ocpp21j.ChargingStationIdentity, signcertificate.Request,
) (signcertificate.Response, error) {
	return signcertificate.Response{}, nil
}

// HandleCall gives the fallback "for an answer that the Decider did not give,
// or that breaks the spec": Pending (ADR 0017) and Rejected (A02.FR.12).
func TestDispatcher_answerWithoutStatus(t *testing.T) {
	t.Parallel()

	for action, test := range map[ocpp21j.Action]struct {
		request, want string
	}{
		ocpp21j.ActionBootNotification: {
			bootRequest, `{"currentTime":"2026-12-25T10:00:01Z",` +
				`"interval":15,"status":"Pending"}`,
		},
		ocpp21j.ActionSignCertificate: {signRequest, statusRejected},
	} {
		// One station each: the fallback Pending would refuse the next message.
		fix := newFixture(emptyAnswers{csms: csms{}})
		fix.expectFallback(t, csms{}, action, test.request, test.want)
	}
}

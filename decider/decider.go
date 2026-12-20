// Package decider holds the Decider port of OCPP 2.1 on the CSMS side.
//
// The engine never invents a business answer. When a message needs one,
// such as whether a Charging Station may register or whether an IdToken may
// charge, the engine asks the Decider of the CSMS. When the Decider does not
// answer in time, the engine sends the answer the spec defines for that
// message, and CALLERROR InternalError where the spec defines none (plan,
// "Decider fallback per message"):
//
//   - BootNotification: status Pending, with a retry interval.
//   - SignCertificate: status Rejected.
//   - GetCertificateStatus: status Failed.
//   - Get15118EVCertificate: status Failed.
//   - Authorize, TransactionEvent and every other message: CALLERROR
//     InternalError.
//
// Proposal: one method per message that needs a business answer, named after
// the message, taking and returning the message types of ocpp21messages.
// The methods of the other messages come with their handlers in M5. The
// gRPC client of the Decider API is in package grpc/decider.
package decider

import (
	"context"

	"github.com/evcorehq/ocpp21j"
	"github.com/evcorehq/ocpp21messages/authorize"
	"github.com/evcorehq/ocpp21messages/bootnotification"
)

// Decider is the port through which the CSMS gives its business answers.
// Each method returns an error when the CSMS gave no answer, for example
// because the context deadline passed; the engine then sends the spec
// fallback.
type Decider interface {
	// BootNotification answers a BootNotificationRequest of the Charging
	// Station station (use cases B01 to B03).
	BootNotification(
		ctx context.Context,
		station ocpp21j.ChargingStationIdentity,
		request bootnotification.Request,
	) (bootnotification.Response, error)
	// Authorize answers an AuthorizeRequest of the Charging Station station
	// (functional block C).
	Authorize(
		ctx context.Context,
		station ocpp21j.ChargingStationIdentity,
		request authorize.Request,
	) (authorize.Response, error)
}

// Package decider holds the Decider port of OCPP 2.1 on the CSMS side.
//
// The engine never invents a business answer. When a message needs one,
// such as whether a Charging Station may register or whether an IdToken may
// charge, the engine asks the Decider of the CSMS. When the Decider does not
// answer in time, package dispatch sends the answer the spec defines for that
// message, and CALLERROR InternalError where the spec defines none (ADR 0017
// in evcorehq/ocpp).
//
// The port has one method per message that needs a business answer, named
// after the message, with the message types of ocpp21messages. The gRPC
// client of the Decider API is in package grpc/decider.
package decider

import (
	"context"

	"github.com/evcorehq/ocpp21j"
	"github.com/evcorehq/ocpp21messages/authorize"
	"github.com/evcorehq/ocpp21messages/bootnotification"
	"github.com/evcorehq/ocpp21messages/datatransfer"
	"github.com/evcorehq/ocpp21messages/signcertificate"
	"github.com/evcorehq/ocpp21messages/transactionevent"
)

// Decider is the port through which the CSMS gives its business answers.
// Each method returns an error when the CSMS gave no answer, for example
// because the context deadline passed; the engine then sends the spec
// fallback.
type Decider interface {
	// Authorize answers an AuthorizeRequest (functional block C).
	Authorize(
		ctx context.Context,
		station ocpp21j.ChargingStationIdentity,
		request authorize.Request,
	) (authorize.Response, error)
	// BootNotification answers a BootNotificationRequest (use cases B01 to
	// B03).
	BootNotification(
		ctx context.Context,
		station ocpp21j.ChargingStationIdentity,
		request bootnotification.Request,
	) (bootnotification.Response, error)
	// DataTransfer answers a DataTransferRequest (use case P02).
	DataTransfer(
		ctx context.Context,
		station ocpp21j.ChargingStationIdentity,
		request datatransfer.Request,
	) (datatransfer.Response, error)
	// SignCertificate answers whether the CSMS can process the Certificate
	// Signing Request (use cases A02 and A03).
	SignCertificate(
		ctx context.Context,
		station ocpp21j.ChargingStationIdentity,
		request signcertificate.Request,
	) (signcertificate.Response, error)
	// TransactionEvent answers a TransactionEventRequest (functional block
	// E): the status of its idToken, and the cost.
	TransactionEvent(
		ctx context.Context,
		station ocpp21j.ChargingStationIdentity,
		request transactionevent.Request,
	) (transactionevent.Response, error)
}

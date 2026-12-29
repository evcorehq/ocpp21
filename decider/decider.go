// Package decider holds the Decider port of OCPP 2.1 on the CSMS side.
//
// The engine never invents a business answer. When a message needs one, such as
// whether a Charging Station may register or whether an IdToken may charge, the
// engine asks the Decider of the CSMS. When the Decider does not answer in
// time, package dispatch sends the answer the spec defines for that message,
// and CALLERROR InternalError where the spec defines none ([ADR 0017] in
// evcorehq/ocpp).
//
// The port has one method per message that needs a business answer, named after
// the message, with the message types of ocpp21messages. The gRPC client of the
// Decider API is in package grpc21/decider of evcorehq/ocpp.
//
// [ADR 0017]: https://github.com/evcorehq/ocpp/blob/main/docs/adr/0017-decider-fallback-per-message.md
package decider

import (
	"context"

	"github.com/evcorehq/ocpp21j"
	"github.com/evcorehq/ocpp21messages/authorize"
	"github.com/evcorehq/ocpp21messages/bootnotification"
	"github.com/evcorehq/ocpp21messages/datatransfer"
	"github.com/evcorehq/ocpp21messages/get15118evcertificate"
	"github.com/evcorehq/ocpp21messages/getcertificatechainstatus"
	"github.com/evcorehq/ocpp21messages/getcertificatestatus"
	"github.com/evcorehq/ocpp21messages/notifyevchargingneeds"
	"github.com/evcorehq/ocpp21messages/notifyevchargingschedule"
	"github.com/evcorehq/ocpp21messages/notifysettlement"
	"github.com/evcorehq/ocpp21messages/openperiodiceventstream"
	"github.com/evcorehq/ocpp21messages/pulldynamicscheduleupdate"
	"github.com/evcorehq/ocpp21messages/signcertificate"
	"github.com/evcorehq/ocpp21messages/transactionevent"
	"github.com/evcorehq/ocpp21messages/vatnumbervalidation"
)

// Decider is the port through which the CSMS gives its business answers.
// Each method returns an error when the CSMS gave no answer, for example
// because the context deadline passed; the engine then sends the spec
// fallback.
//
//nolint:interfacebloat // The spec has 14 messages that need a decision.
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
	// Get15118EVCertificate answers a Get15118EVCertificateRequest
	// (use cases M01 and M02).
	Get15118EVCertificate(
		ctx context.Context,
		station ocpp21j.ChargingStationIdentity,
		request get15118evcertificate.Request,
	) (get15118evcertificate.Response, error)
	// GetCertificateChainStatus answers a GetCertificateChainStatusRequest
	// (use case M07).
	GetCertificateChainStatus(
		ctx context.Context,
		station ocpp21j.ChargingStationIdentity,
		request getcertificatechainstatus.Request,
	) (getcertificatechainstatus.Response, error)
	// GetCertificateStatus answers a GetCertificateStatusRequest
	// (use case M06).
	GetCertificateStatus(
		ctx context.Context,
		station ocpp21j.ChargingStationIdentity,
		request getcertificatestatus.Request,
	) (getcertificatestatus.Response, error)
	// NotifyEVChargingNeeds answers a NotifyEVChargingNeedsRequest
	// (use cases K15 and K17 to K19).
	NotifyEVChargingNeeds(
		ctx context.Context,
		station ocpp21j.ChargingStationIdentity,
		request notifyevchargingneeds.Request,
	) (notifyevchargingneeds.Response, error)
	// NotifyEVChargingSchedule answers a NotifyEVChargingScheduleRequest
	// (use cases K15 to K19).
	NotifyEVChargingSchedule(
		ctx context.Context,
		station ocpp21j.ChargingStationIdentity,
		request notifyevchargingschedule.Request,
	) (notifyevchargingschedule.Response, error)
	// NotifySettlement answers a NotifySettlementRequest
	// (use case C21).
	NotifySettlement(
		ctx context.Context,
		station ocpp21j.ChargingStationIdentity,
		request notifysettlement.Request,
	) (notifysettlement.Response, error)
	// OpenPeriodicEventStream answers an OpenPeriodicEventStreamRequest
	// (use case N11).
	OpenPeriodicEventStream(
		ctx context.Context,
		station ocpp21j.ChargingStationIdentity,
		request openperiodiceventstream.Request,
	) (openperiodiceventstream.Response, error)
	// PullDynamicScheduleUpdate answers a PullDynamicScheduleUpdateRequest
	// (use case K28).
	PullDynamicScheduleUpdate(
		ctx context.Context,
		station ocpp21j.ChargingStationIdentity,
		request pulldynamicscheduleupdate.Request,
	) (pulldynamicscheduleupdate.Response, error)
	// VatNumberValidation answers a VatNumberValidationRequest
	// (use case C18).
	VatNumberValidation(
		ctx context.Context,
		station ocpp21j.ChargingStationIdentity,
		request vatnumbervalidation.Request,
	) (vatnumbervalidation.Response, error)
}

package dispatch

import (
	"context"
	"fmt"
	"time"

	"github.com/evcorehq/ocpp21/decider"
	"github.com/evcorehq/ocpp21j"
	"github.com/evcorehq/ocpp21messages/authorize"
	"github.com/evcorehq/ocpp21messages/bootnotification"
	"github.com/evcorehq/ocpp21messages/datatransfer"
	"github.com/evcorehq/ocpp21messages/heartbeat"
	"github.com/evcorehq/ocpp21messages/signcertificate"
	"github.com/evcorehq/ocpp21messages/transactionevent"
	types "github.com/evcorehq/ocpp21types"
)

// answerAuthorize answers with the answer of the Decider (functional block
// C). The engine stores no IdToken, so there is no fallback.
func answerAuthorize(
	ctx context.Context,
	dispatcher *Dispatcher,
	identity ocpp21j.ChargingStationIdentity,
	request authorize.Request,
) (authorize.Response, error) {
	return ask(fitting(decider.Decider.Authorize, authorizeRules()...))(
		ctx, dispatcher, identity, request,
	)
}

// answerBoot answers with the status and the interval of the Decider (use
// cases B01 to B03), or status Pending with [BootRetryInterval], and with the
// clock of the engine.
func answerBoot(
	ctx context.Context,
	dispatcher *Dispatcher,
	identity ocpp21j.ChargingStationIdentity,
	request bootnotification.Request,
) (bootnotification.Response, error) {
	answer, fault := decide(ctx, dispatcher, func(
		ctx context.Context, csms decider.Decider,
	) (bootnotification.Response, error) {
		return csms.BootNotification(ctx, identity, request)
	})

	// The Decider can need a while, so the time comes after its answer.
	now, err := dispatcher.currentTime()
	if err != nil {
		return bootnotification.Response{}, err
	}

	if fault != nil {
		return fallBack(pending, now, fault)
	}

	return bootnotification.NewResponse(bootnotification.ResponseFields{
		CurrentTime: now,
		Interval:    answer.Interval(),
		Status:      answer.Status(),
		StatusInfo:  answer.StatusInfo(),
		CustomData:  answer.CustomData(),
	})
}

// pending returns the answer to a BootNotificationRequest without a Decider.
func pending(now types.DateTime) (bootnotification.Response, error) {
	interval, err := types.NewInteger(BootRetryInterval)
	if err != nil {
		// Unreachable: the interval is an integer of the spec.
		return bootnotification.Response{}, fmt.Errorf("interval: %w", err)
	}

	return bootnotification.NewResponse(bootnotification.ResponseFields{
		CurrentTime: now,
		Interval:    interval,
		Status:      types.RegistrationStatusEnumTypePending,
		StatusInfo:  nil,
		CustomData:  nil,
	})
}

// answerDataTransfer answers with the answer of the Decider, which answers
// UnknownVendorId itself for a vendorId it has no handler for (use case P02).
// Without a Decider the CSMS implements no vendorId, so the answer is
// UnknownVendorId (P02.FR.06).
func answerDataTransfer(
	ctx context.Context,
	dispatcher *Dispatcher,
	identity ocpp21j.ChargingStationIdentity,
	request datatransfer.Request,
) (datatransfer.Response, error) {
	if dispatcher.decider == nil {
		return datatransfer.NewResponse(datatransfer.ResponseFields{
			Status:     types.DataTransferStatusEnumTypeUnknownVendorId,
			StatusInfo: nil,
			Data:       nil,
			CustomData: nil,
		})
	}

	return decide(ctx, dispatcher, func(
		ctx context.Context, csms decider.Decider,
	) (datatransfer.Response, error) {
		return csms.DataTransfer(ctx, identity, request)
	})
}

// answerHeartbeat answers with the current time of the CSMS (use case G02).
func answerHeartbeat(
	_ context.Context,
	dispatcher *Dispatcher,
	_ ocpp21j.ChargingStationIdentity,
	_ heartbeat.Request,
) (heartbeat.Response, error) {
	now, err := dispatcher.currentTime()
	if err != nil {
		return heartbeat.Response{}, err
	}

	return heartbeat.NewResponse(heartbeat.ResponseFields{
		CurrentTime: now, CustomData: nil,
	}), nil
}

// answerSignCertificate answers with the answer of the Decider, or status
// Rejected: the CSMS cannot process the request (A02.FR.12, A03.FR.12).
func answerSignCertificate(
	ctx context.Context,
	dispatcher *Dispatcher,
	identity ocpp21j.ChargingStationIdentity,
	request signcertificate.Request,
) (signcertificate.Response, error) {
	return askOr(decider.Decider.SignCertificate, noSignature)(
		ctx, dispatcher, identity, request,
	)
}

// noSignature answers that the CSMS cannot process the request.
func noSignature(signcertificate.Request) (signcertificate.Response, error) {
	return signcertificate.NewResponse(signcertificate.ResponseFields{
		Status:     types.GenericStatusEnumTypeRejected,
		StatusInfo: nil,
		CustomData: nil,
	})
}

// answerTransactionEvent answers with the answer of the Decider (functional
// block E). Without one, a request that has an idToken needs an answer of the
// CSMS (E01.FR.12), so the Charging Station gets a CALLERROR and sends it
// again (E13). An idToken of type NoAuthorization is accepted, because the spec
// leaves no other answer (C02.FR.02). A request without an idToken gets an
// empty response.
func answerTransactionEvent(
	ctx context.Context,
	dispatcher *Dispatcher,
	identity ocpp21j.ChargingStationIdentity,
	request transactionevent.Request,
) (transactionevent.Response, error) {
	answer, err := ask(fitting(
		decider.Decider.TransactionEvent, transactionRules()...,
	))(ctx, dispatcher, identity, request)

	switch {
	case err == nil:
		return answer, nil
	case request.IdToken() == nil:
		return fallBack(noAnswerNeeded, request, err)
	case needsNoAuthorization(request):
		return fallBack(acceptUsable, answer, err)
	default:
		return answer, err
	}
}

// noAnswerNeeded answers a request without an idToken: every field of the
// response is optional.
func noAnswerNeeded(
	transactionevent.Request,
) (transactionevent.Response, error) {
	return transactionevent.Response{}, nil
}

// acceptUsable is acceptNoAuthorization without the other fields of answer when
// these have no JSON form, for example because of their customData. The idToken
// needs no answer of the Decider, so a broken one must not refuse it.
func acceptUsable(
	answer transactionevent.Response,
) (transactionevent.Response, error) {
	accepted, err := acceptNoAuthorization(answer)
	if err != nil {
		return accepted, err
	}

	_, err = ocpp21j.EncodeResponse(accepted)
	if err != nil {
		return acceptNoAuthorization(transactionevent.Response{})
	}

	return accepted, nil
}

// acceptNoAuthorization answers that charging is allowed. The other fields of
// the answer stay, such as the running cost and the limit of the
// transaction.
func acceptNoAuthorization(
	answer transactionevent.Response,
) (transactionevent.Response, error) {
	info, err := types.NewIdTokenInfoType(types.IdTokenInfoTypeFields{
		Status:              types.AuthorizationStatusEnumTypeAccepted,
		CacheExpiryDateTime: nil,
		ChargingPriority:    nil,
		Language1:           nil,
		EvseId:              nil,
		Language2:           nil,
		GroupIdToken:        nil,
		PersonalMessage:     nil,
		CustomData:          nil,
	})
	if err != nil {
		// Unreachable: Accepted is a status of the spec.
		return transactionevent.Response{}, fmt.Errorf("idTokenInfo: %w", err)
	}

	return transactionevent.NewResponse(transactionevent.ResponseFields{
		TotalCost:                   answer.TotalCost(),
		ChargingPriority:            answer.ChargingPriority(),
		IdTokenInfo:                 &info,
		UpdatedPersonalMessage:      answer.UpdatedPersonalMessage(),
		UpdatedPersonalMessageExtra: answer.UpdatedPersonalMessageExtra(),
		TransactionLimit:            answer.TransactionLimit(),
		CustomData:                  answer.CustomData(),
	})
}

// currentTime returns the current time of the CSMS as a dateTime. The clock of
// a Charging Station needs no more than milliseconds.
func (d *Dispatcher) currentTime() (types.DateTime, error) {
	now, err := types.NewDateTime(
		d.now().UTC().Truncate(time.Millisecond).Format(time.RFC3339Nano),
	)
	if err != nil {
		return types.DateTime{}, fmt.Errorf("current time: %w", err)
	}

	return now, nil
}

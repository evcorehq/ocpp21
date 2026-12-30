package dispatch

import (
	"context"
	"errors"
	"fmt"

	"github.com/evcorehq/ocpp21/decider"
	"github.com/evcorehq/ocpp21j"
	"github.com/evcorehq/ocpp21messages/get15118evcertificate"
	"github.com/evcorehq/ocpp21messages/getcertificatechainstatus"
	"github.com/evcorehq/ocpp21messages/getcertificatestatus"
	"github.com/evcorehq/ocpp21messages/notifyevchargingneeds"
	"github.com/evcorehq/ocpp21messages/notifysettlement"
	"github.com/evcorehq/ocpp21messages/openperiodiceventstream"
	"github.com/evcorehq/ocpp21messages/pulldynamicscheduleupdate"
	types "github.com/evcorehq/ocpp21types"
)

// askFunc is a method of the Decider.
type askFunc[Q ocpp21j.RequestPayload, R ocpp21j.ResponsePayload] func(
	csms decider.Decider,
	ctx context.Context,
	identity ocpp21j.ChargingStationIdentity,
	request Q,
) (R, error)

// fallbackFunc returns the answer that the spec has for a CSMS that cannot
// process the request.
type fallbackFunc[Q ocpp21j.RequestPayload, R ocpp21j.ResponsePayload] func(
	request Q,
) (R, error)

// decisions returns the handler of each message whose answer comes from the
// Decider without a change.
func decisions() map[ocpp21j.Action]handler {
	return map[ocpp21j.Action]handler{
		ocpp21j.ActionGet15118EVCertificate: question(
			ocpp21j.ActionGet15118EVCertificate,
			askOr(fitting(
				decider.Decider.Get15118EVCertificate, contractRules()...,
			), noContract),
		),
		ocpp21j.ActionGetCertificateChainStatus: question(
			ocpp21j.ActionGetCertificateChainStatus, answerChainStatus,
		),
		ocpp21j.ActionGetCertificateStatus: question(
			ocpp21j.ActionGetCertificateStatus,
			askOr(decider.Decider.GetCertificateStatus, noCertificateStatus),
		),
		ocpp21j.ActionNotifyEVChargingNeeds: decision(
			ocpp21j.ActionNotifyEVChargingNeeds,
			askOr(decider.Decider.NotifyEVChargingNeeds, noChargingProfile),
		),
		ocpp21j.ActionNotifyEVChargingSchedule: decision(
			ocpp21j.ActionNotifyEVChargingSchedule,
			ask(decider.Decider.NotifyEVChargingSchedule),
		),
		ocpp21j.ActionNotifySettlement: decision(
			ocpp21j.ActionNotifySettlement,
			askOr(decider.Decider.NotifySettlement, noReceipt),
		),
		ocpp21j.ActionOpenPeriodicEventStream: decision(
			ocpp21j.ActionOpenPeriodicEventStream,
			askOr(decider.Decider.OpenPeriodicEventStream, noStream),
		),
		ocpp21j.ActionPullDynamicScheduleUpdate: question(
			ocpp21j.ActionPullDynamicScheduleUpdate,
			askOr(fitting(
				decider.Decider.PullDynamicScheduleUpdate,
				updateAnswerRules()...,
			), noScheduleUpdate),
		),
		ocpp21j.ActionVatNumberValidation: question(
			ocpp21j.ActionVatNumberValidation,
			ask(fitting(
				decider.Decider.VatNumberValidation, vatRules()...,
			)),
		),
	}
}

// decision returns the handler of a message that reports something to the
// CSMS, so that it gives an event.
func decision[Q ocpp21j.RequestPayload, R ocpp21j.ResponsePayload](
	action ocpp21j.Action,
	answer answerFunc[Q, R],
) handler {
	return handle(action, answer, saveEvent[Q, R])
}

// question returns the handler of a message that only asks the CSMS
// something. It gives no event.
func question[Q ocpp21j.RequestPayload, R ocpp21j.ResponsePayload](
	action ocpp21j.Action,
	answer answerFunc[Q, R],
) handler {
	return handle(action, answer, saveNothing[Q, R])
}

// ask answers with the answer of the Decider. Without one the Charging Station
// gets a CALLERROR, because the spec has no answer for it.
func ask[Q ocpp21j.RequestPayload, R ocpp21j.ResponsePayload](
	asked askFunc[Q, R],
) answerFunc[Q, R] {
	return func(
		ctx context.Context,
		dispatcher *Dispatcher,
		identity ocpp21j.ChargingStationIdentity,
		request Q,
	) (R, error) {
		return decide(ctx, dispatcher, func(
			ctx context.Context, csms decider.Decider,
		) (R, error) {
			return asked(csms, ctx, identity, request)
		})
	}
}

// askOr answers with the answer of the Decider, or with the fallback.
func askOr[Q ocpp21j.RequestPayload, R ocpp21j.ResponsePayload](
	asked askFunc[Q, R],
	fallback fallbackFunc[Q, R],
) answerFunc[Q, R] {
	answer := ask(asked)

	return func(
		ctx context.Context,
		dispatcher *Dispatcher,
		identity ocpp21j.ChargingStationIdentity,
		request Q,
	) (R, error) {
		response, err := answer(ctx, dispatcher, identity, request)
		if err != nil {
			return fallBack(fallback, request, err)
		}

		return response, nil
	}
}

// fallbackError is the fault of the CSMS next to a fallback, which the
// Charging Station gets as its answer.
type fallbackError struct{ fault error }

// Error returns the text of the fault.
func (f fallbackError) Error() string {
	return f.fault.Error()
}

// Unwrap returns the fault.
func (f fallbackError) Unwrap() error {
	return f.fault
}

// fallBack returns the fallback for an answer that failed with err. It also
// returns a [fallbackError], unless there is no Decider that could answer.
//
//nolint:ireturn // R is the response type of one Action.
func fallBack[V any, R ocpp21j.ResponsePayload](
	fallback func(value V) (R, error), value V, err error,
) (R, error) {
	response, failed := fallback(value)

	switch {
	case failed != nil:
		return response, failed
	case errors.Is(err, errNoDecider):
		return response, nil
	default:
		return response, fallbackError{fault: err}
	}
}

// noContract answers that the CSMS has no contract certificate for the EV:
// status Failed, with an empty exiResponse, because the CSMS has no
// CertificateInstallationRes to send (ADR 0017 in evcorehq/ocpp).
func noContract(
	get15118evcertificate.Request,
) (get15118evcertificate.Response, error) {
	var nothing types.String17000

	return get15118evcertificate.NewResponse(
		get15118evcertificate.ResponseFields{
			Status:             types.Iso15118EVCertificateStatusEnumTypeFailed,
			ExiResponse:        nothing,
			RemainingContracts: nil,
			StatusInfo:         nil,
			CustomData:         nil,
		},
	)
}

// answerChainStatus answers with the answer of the Decider, or status Failed
// for each certificate (use case M07): the CSMS made no request to a URL.
func answerChainStatus(
	ctx context.Context,
	dispatcher *Dispatcher,
	identity ocpp21j.ChargingStationIdentity,
	request getcertificatechainstatus.Request,
) (getcertificatechainstatus.Response, error) {
	return askOr(
		fitting(
			decider.Decider.GetCertificateChainStatus, chainRules()...,
		),
		func(
			request getcertificatechainstatus.Request,
		) (getcertificatechainstatus.Response, error) {
			now, err := dispatcher.currentTime()
			if err != nil {
				return getcertificatechainstatus.Response{}, err
			}

			return noChainStatus(request, now)
		},
	)(ctx, dispatcher, identity, request)
}

// noChainStatus answers that the CSMS could not get the status of any
// certificate (M07.FR.02 and M07.FR.05). nextUpdate is now, so that the
// Charging Station can ask again at once (M07.FR.10).
func noChainStatus(
	request getcertificatechainstatus.Request, now types.DateTime,
) (getcertificatechainstatus.Response, error) {
	certificates := request.CertificateStatusRequests()
	failed := make([]types.CertificateStatusType, len(certificates))

	for index, certificate := range certificates {
		status, err := types.NewCertificateStatusType(
			types.CertificateStatusTypeFields{
				Source:              certificate.Source(),
				Status:              types.CertificateStatusEnumTypeFailed,
				NextUpdate:          now,
				CertificateHashData: certificate.CertificateHashData(),
				CustomData:          nil,
			},
		)
		if err != nil {
			// Unreachable: the request is valid.
			return getcertificatechainstatus.Response{},
				fmt.Errorf("certificateStatus: %w", err)
		}

		failed[index] = status
	}

	return getcertificatechainstatus.NewResponse(
		getcertificatechainstatus.ResponseFields{
			CertificateStatus: failed, CustomData: nil,
		},
	)
}

// noCertificateStatus answers that the CSMS could not get the OCSP status
// (M06.FR.04).
func noCertificateStatus(
	getcertificatestatus.Request,
) (getcertificatestatus.Response, error) {
	return getcertificatestatus.NewResponse(getcertificatestatus.ResponseFields{
		Status:     types.GetCertificateStatusEnumTypeFailed,
		OcspResult: nil,
		StatusInfo: nil,
		CustomData: nil,
	})
}

// noChargingProfile answers that the CSMS will not send a charging schedule:
// status Rejected (K15.FR.04). In ISO 15118-20, Rejected says that the energy
// transfer is not allowed, so the status is NoChargingProfile there
// (K18.FR.04 and K19.FR.04). Only ISO 15118-20 has a controlMode.
func noChargingProfile(
	request notifyevchargingneeds.Request,
) (notifyevchargingneeds.Response, error) {
	status := types.NotifyEVChargingNeedsStatusEnumTypeRejected
	if request.ChargingNeeds().ControlMode() != nil {
		status = types.NotifyEVChargingNeedsStatusEnumTypeNoChargingProfile
	}

	return notifyevchargingneeds.NewResponse(
		notifyevchargingneeds.ResponseFields{
			Status: status, StatusInfo: nil, CustomData: nil,
		},
	)
}

// noReceipt answers without a receipt: every field of the response is
// optional.
func noReceipt(notifysettlement.Request) (notifysettlement.Response, error) {
	return notifysettlement.Response{}, nil
}

// noStream answers that the CSMS cannot process the stream (N11.FR.05).
func noStream(
	openperiodiceventstream.Request,
) (openperiodiceventstream.Response, error) {
	return openperiodiceventstream.NewResponse(
		openperiodiceventstream.ResponseFields{
			Status:     types.GenericStatusEnumTypeRejected,
			StatusInfo: nil,
			CustomData: nil,
		},
	)
}

// noScheduleUpdate answers that the CSMS has no data for the schedule: "If no
// data can be provided by CSMS, then the response will only contain status"
// (Messages, section 1.62.2).
func noScheduleUpdate(
	pulldynamicscheduleupdate.Request,
) (pulldynamicscheduleupdate.Response, error) {
	return pulldynamicscheduleupdate.NewResponse(
		pulldynamicscheduleupdate.ResponseFields{
			Status:         types.ChargingProfileStatusEnumTypeRejected,
			ScheduleUpdate: nil,
			StatusInfo:     nil,
			CustomData:     nil,
		},
	)
}

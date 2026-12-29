package dispatch

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"

	"github.com/evcorehq/ocpp21/chargingstation"
	"github.com/evcorehq/ocpp21/events"
	"github.com/evcorehq/ocpp21j"
	"github.com/evcorehq/ocpp21messages/batteryswap"
	"github.com/evcorehq/ocpp21messages/bootnotification"
	"github.com/evcorehq/ocpp21messages/clearedcharginglimit"
	"github.com/evcorehq/ocpp21messages/closeperiodiceventstream"
	"github.com/evcorehq/ocpp21messages/datatransfer"
	"github.com/evcorehq/ocpp21messages/firmwarestatusnotification"
	"github.com/evcorehq/ocpp21messages/logstatusnotification"
	"github.com/evcorehq/ocpp21messages/metervalues"
	"github.com/evcorehq/ocpp21messages/notifycharginglimit"
	"github.com/evcorehq/ocpp21messages/notifycustomerinformation"
	"github.com/evcorehq/ocpp21messages/notifyderalarm"
	"github.com/evcorehq/ocpp21messages/notifyderstartstop"
	"github.com/evcorehq/ocpp21messages/notifydisplaymessages"
	"github.com/evcorehq/ocpp21messages/notifyevent"
	"github.com/evcorehq/ocpp21messages/notifymonitoringreport"
	"github.com/evcorehq/ocpp21messages/notifyprioritycharging"
	"github.com/evcorehq/ocpp21messages/notifyreport"
	"github.com/evcorehq/ocpp21messages/publishfirmwarestatusnotification"
	"github.com/evcorehq/ocpp21messages/reportchargingprofiles"
	"github.com/evcorehq/ocpp21messages/reportdercontrol"
	"github.com/evcorehq/ocpp21messages/reservationstatusupdate"
	"github.com/evcorehq/ocpp21messages/securityeventnotification"
	"github.com/evcorehq/ocpp21messages/statusnotification"
	"github.com/evcorehq/ocpp21messages/transactionevent"
)

// errResponse marks a fault that the CSMS made, so that it is not taken for
// one of the request.
var errResponse = errors.New("encode")

// handler answers the CALL of one Action and returns the Payload of the
// CallResult. When the Payload is a fallback, the handler returns it together
// with the fault of the CSMS. Without a Payload, the CALL gets a CallError.
type handler func(
	ctx context.Context,
	dispatcher *Dispatcher,
	station chargingstation.ChargingStation,
	payload json.RawMessage,
) (json.RawMessage, error)

// answerFunc returns the response to a request of the Charging Station. With a
// [fallbackError], the response is valid and goes to the Charging Station.
type answerFunc[Q ocpp21j.RequestPayload, R ocpp21j.ResponsePayload] func(
	ctx context.Context,
	dispatcher *Dispatcher,
	identity ocpp21j.ChargingStationIdentity,
	request Q,
) (R, error)

// exchange is a request of a Charging Station with its response.
type exchange[Q ocpp21j.RequestPayload, R ocpp21j.ResponsePayload] struct {
	station  chargingstation.ChargingStation
	request  Q
	response R
}

// saveFunc saves what an exchange reported, with its event.
type saveFunc[Q ocpp21j.RequestPayload, R ocpp21j.ResponsePayload] func(
	ctx context.Context,
	dispatcher *Dispatcher,
	done exchange[Q, R],
	record events.Record,
) error

// handlers returns the handler of each Action that the Dispatcher answers.
func handlers() map[ocpp21j.Action]handler {
	all := map[ocpp21j.Action]handler{
		ocpp21j.ActionAuthorize: handle(
			ocpp21j.ActionAuthorize, answerAuthorize, saveNothing,
		),
		ocpp21j.ActionBootNotification: handle(
			ocpp21j.ActionBootNotification, answerBoot, saveBoot,
		),
		ocpp21j.ActionDataTransfer: handle(
			ocpp21j.ActionDataTransfer, answerDataTransfer,
			saveEvent[datatransfer.Request, datatransfer.Response],
		),
		ocpp21j.ActionHeartbeat: handle(
			ocpp21j.ActionHeartbeat, answerHeartbeat, saveNothing,
		),
		ocpp21j.ActionMeterValues: handle(
			ocpp21j.ActionMeterValues, acknowledge, saveMeterValues,
		),
		ocpp21j.ActionNotifyReport: handle(
			ocpp21j.ActionNotifyReport, acknowledge, saveReport,
		),
		ocpp21j.ActionSignCertificate: handle(
			ocpp21j.ActionSignCertificate, answerSignCertificate, saveNothing,
		),
		ocpp21j.ActionStatusNotification: handle(
			ocpp21j.ActionStatusNotification, acknowledge, saveStatus,
		),
		ocpp21j.ActionTransactionEvent: handle(
			ocpp21j.ActionTransactionEvent, answerTransactionEvent,
			saveTransactionEvent,
		),
	}

	maps.Copy(all, reports())
	maps.Copy(all, firmwareReports())
	maps.Copy(all, energyReports())
	maps.Copy(all, decisions())

	return all
}

// reports returns the handler of each message that the engine keeps only as
// an event.
func reports() map[ocpp21j.Action]handler {
	return map[ocpp21j.Action]handler{
		ocpp21j.ActionLogStatusNotification: report[
			logstatusnotification.Request,
			logstatusnotification.Response,
		](ocpp21j.ActionLogStatusNotification),
		ocpp21j.ActionNotifyCustomerInformation: report[
			notifycustomerinformation.Request,
			notifycustomerinformation.Response,
		](ocpp21j.ActionNotifyCustomerInformation),
		ocpp21j.ActionNotifyDisplayMessages: report[
			notifydisplaymessages.Request,
			notifydisplaymessages.Response,
		](ocpp21j.ActionNotifyDisplayMessages),
		ocpp21j.ActionNotifyEvent: report[
			notifyevent.Request,
			notifyevent.Response,
		](ocpp21j.ActionNotifyEvent),
		ocpp21j.ActionNotifyMonitoringReport: report[
			notifymonitoringreport.Request,
			notifymonitoringreport.Response,
		](ocpp21j.ActionNotifyMonitoringReport),
		ocpp21j.ActionReservationStatusUpdate: report[
			reservationstatusupdate.Request,
			reservationstatusupdate.Response,
		](ocpp21j.ActionReservationStatusUpdate),
		ocpp21j.ActionSecurityEventNotification: report[
			securityeventnotification.Request,
			securityeventnotification.Response,
		](ocpp21j.ActionSecurityEventNotification),
	}
}

// firmwareReports returns the same as reports, for the messages about firmware.
func firmwareReports() map[ocpp21j.Action]handler {
	return map[ocpp21j.Action]handler{
		ocpp21j.ActionFirmwareStatusNotification: report[
			firmwarestatusnotification.Request,
			firmwarestatusnotification.Response,
		](ocpp21j.ActionFirmwareStatusNotification),
		ocpp21j.ActionPublishFirmwareStatusNotification: report[
			publishfirmwarestatusnotification.Request,
			publishfirmwarestatusnotification.Response,
		](ocpp21j.ActionPublishFirmwareStatusNotification),
	}
}

// energyReports returns the same as reports, for the messages about charging
// limits, event streams, batteries and distributed energy resources.
func energyReports() map[ocpp21j.Action]handler {
	return map[ocpp21j.Action]handler{
		ocpp21j.ActionBatterySwap: report[
			batteryswap.Request,
			batteryswap.Response,
		](ocpp21j.ActionBatterySwap),
		ocpp21j.ActionClearedChargingLimit: report[
			clearedcharginglimit.Request,
			clearedcharginglimit.Response,
		](ocpp21j.ActionClearedChargingLimit),
		ocpp21j.ActionClosePeriodicEventStream: report[
			closeperiodiceventstream.Request,
			closeperiodiceventstream.Response,
		](ocpp21j.ActionClosePeriodicEventStream),
		ocpp21j.ActionNotifyChargingLimit: report[
			notifycharginglimit.Request,
			notifycharginglimit.Response,
		](ocpp21j.ActionNotifyChargingLimit),
		ocpp21j.ActionNotifyDERAlarm: report[
			notifyderalarm.Request,
			notifyderalarm.Response,
		](ocpp21j.ActionNotifyDERAlarm),
		ocpp21j.ActionNotifyDERStartStop: report[
			notifyderstartstop.Request,
			notifyderstartstop.Response,
		](ocpp21j.ActionNotifyDERStartStop),
		ocpp21j.ActionNotifyPriorityCharging: report[
			notifyprioritycharging.Request,
			notifyprioritycharging.Response,
		](ocpp21j.ActionNotifyPriorityCharging),
		ocpp21j.ActionReportChargingProfiles: report[
			reportchargingprofiles.Request,
			reportchargingprofiles.Response,
		](ocpp21j.ActionReportChargingProfiles),
		ocpp21j.ActionReportDERControl: report[
			reportdercontrol.Request,
			reportdercontrol.Response,
		](ocpp21j.ActionReportDERControl),
	}
}

// handle returns the handler of an Action: it decodes the request, gets the
// response from answer, saves both with save, and encodes the response.
func handle[Q ocpp21j.RequestPayload, R ocpp21j.ResponsePayload](
	action ocpp21j.Action,
	answer answerFunc[Q, R],
	save saveFunc[Q, R],
) handler {
	return func(
		ctx context.Context,
		dispatcher *Dispatcher,
		station chargingstation.ChargingStation,
		payload json.RawMessage,
	) (json.RawMessage, error) {
		request, err := ocpp21j.DecodeRequest[Q](payload)
		if err != nil {
			return nil, err
		}

		response, fault := answer(ctx, dispatcher, station.Identity(), request)
		if !hasResponse(fault) {
			return nil, fault
		}

		done := exchange[Q, R]{
			station: station, request: request, response: response,
		}

		sent, err := finish(ctx, dispatcher, action, done, save)

		return sent, errors.Join(fault, err)
	}
}

// hasResponse reports whether an answer has a response, although the CSMS may
// have failed: then the response is a fallback. The fault that the CSMS gave
// can hold the fallbackError of another CALL, so only the outer error counts.
func hasResponse(fault error) bool {
	//nolint:errorlint // see above
	_, isFallback := fault.(fallbackError)

	return fault == nil || isFallback
}

// finish saves an exchange and its event, and returns the response as the
// JSON of the spec.
func finish[Q ocpp21j.RequestPayload, R ocpp21j.ResponsePayload](
	ctx context.Context,
	dispatcher *Dispatcher,
	action ocpp21j.Action,
	done exchange[Q, R],
	save saveFunc[Q, R],
) (json.RawMessage, error) {
	received, err := ocpp21j.EncodeRequest(done.request)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", errResponse, err)
	}

	sent, err := ocpp21j.EncodeResponse(done.response)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", errResponse, err)
	}

	err = save(ctx, dispatcher, done, dispatcher.record(
		done.station.Identity(), action, received, sent,
	))
	if err != nil {
		return nil, fmt.Errorf("save: %w", err)
	}

	return sent, nil
}

// report returns the handler of a message that only reports something: the
// CSMS answers with an empty response and saves the event.
func report[Q ocpp21j.RequestPayload, R ocpp21j.ResponsePayload](
	action ocpp21j.Action,
) handler {
	return handle(action, acknowledge[Q, R], saveEvent[Q, R])
}

// acknowledge answers with the response that has no fields.
//
//nolint:ireturn // R is a type parameter, not an interface.
func acknowledge[Q ocpp21j.RequestPayload, R ocpp21j.ResponsePayload](
	context.Context, *Dispatcher, ocpp21j.ChargingStationIdentity, Q,
) (R, error) {
	var empty R

	return empty, nil
}

// saveNothing saves nothing: the CSMS already knows of a message that its
// Decider answered, and a heartbeat says nothing.
func saveNothing[Q ocpp21j.RequestPayload, R ocpp21j.ResponsePayload](
	context.Context, *Dispatcher, exchange[Q, R], events.Record,
) error {
	return nil
}

// saveEvent saves only the event.
func saveEvent[Q ocpp21j.RequestPayload, R ocpp21j.ResponsePayload](
	ctx context.Context,
	dispatcher *Dispatcher,
	_ exchange[Q, R],
	record events.Record,
) error {
	//nolint:wrapcheck // handle wraps the error.
	return dispatcher.store.SaveEvents(ctx, record)
}

func saveBoot(
	ctx context.Context,
	dispatcher *Dispatcher,
	done exchange[bootnotification.Request, bootnotification.Response],
	record events.Record,
) error {
	booted, err := done.station.Boot(done.request, done.response.Status())
	if err != nil {
		return err //nolint:wrapcheck // handle wraps the error.
	}

	//nolint:wrapcheck // handle wraps the error.
	return dispatcher.store.SaveChargingStation(ctx, booted, record)
}

func saveStatus(
	ctx context.Context,
	dispatcher *Dispatcher,
	done exchange[statusnotification.Request, statusnotification.Response],
	record events.Record,
) error {
	//nolint:wrapcheck // handle wraps the error.
	return dispatcher.store.SaveChargingStation(
		ctx, done.station.ReportStatus(done.request, record.ReceivedAt),
		record,
	)
}

func saveMeterValues(
	ctx context.Context,
	dispatcher *Dispatcher,
	done exchange[metervalues.Request, metervalues.Response],
	record events.Record,
) error {
	//nolint:wrapcheck // handle wraps the error.
	return dispatcher.store.SaveChargingStation(
		ctx, done.station.RecordMeterValues(done.request), record,
	)
}

func saveReport(
	ctx context.Context,
	dispatcher *Dispatcher,
	done exchange[notifyreport.Request, notifyreport.Response],
	record events.Record,
) error {
	//nolint:wrapcheck // handle wraps the error.
	return dispatcher.store.SaveReport(
		ctx, done.station.Identity(), done.request.ReportData(), record,
	)
}

func saveTransactionEvent(
	ctx context.Context,
	dispatcher *Dispatcher,
	done exchange[transactionevent.Request, transactionevent.Response],
	record events.Record,
) error {
	//nolint:wrapcheck // handle wraps the error.
	return dispatcher.store.SaveTransactionEvent(
		ctx, done.station.Identity(), done.request, record,
	)
}

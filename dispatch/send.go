package dispatch

import (
	"context"
	"errors"
	"fmt"

	"github.com/evcorehq/ocpp21/chargingstation"
	"github.com/evcorehq/ocpp21/events"
	"github.com/evcorehq/ocpp21j"
	"github.com/evcorehq/ocpp21messages/notifyperiodiceventstream"
)

// ErrSendRefused reports a SEND message that the Dispatcher did not take: the
// CSMS has not accepted the Charging Station, or the Action is not one that a
// Charging Station sends with a SEND message.
var ErrSendRefused = errors.New("dispatch: refused SEND message")

// HandleSend takes a SEND message of the Charging Station with the given
// identity, and saves its event. The only one is NotifyPeriodicEventStream
// (use case N11). A signed SEND message is the normal one in it (Part 4,
// section 7.2).
//
// A SEND message gets no answer, also when it breaks a rule (Part 4, section
// 4.2.4). So the error is the only sign of a message that was not taken. It is
// or wraps [ErrSendRefused], an [*ocpp21j.PayloadError] or the fault of the
// store.
func (d *Dispatcher) HandleSend(
	ctx context.Context,
	identity ocpp21j.ChargingStationIdentity,
	message ocpp21j.Send,
) error {
	message, err := normal(message)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrSendRefused, err)
	}

	action := message.Action()

	station, err := d.station(ctx, identity)
	if err != nil {
		return err
	}

	if action != ocpp21j.ActionNotifyPeriodicEventStream ||
		!station.MaySend(everyMessage(action)) {
		return fmt.Errorf("%w: %s", ErrSendRefused, action)
	}

	request, err := ocpp21j.DecodeRequest[notifyperiodiceventstream.Request](
		message.Payload(),
	)
	if err != nil {
		return fmt.Errorf(wrapAction, action, err)
	}

	received, err := ocpp21j.EncodeRequest(request)
	if err != nil {
		return fmt.Errorf(wrapAction, action, err)
	}

	record := events.Record{
		Identity: identity,
		Event: events.MessageReceived{
			Action: action, Request: received, Response: nil,
		},
		ReceivedAt: d.receivedAt(),
	}

	return d.saveSend(ctx, station, action, record)
}

// saveSend saves the event of a SEND message, and the Charging Station when the
// message ended an instruction.
func (d *Dispatcher) saveSend(
	ctx context.Context,
	station chargingstation.ChargingStation,
	action ocpp21j.Action,
	record events.Record,
) error {
	var err error

	station, ended := station.Sent(everyMessage(action))
	if ended {
		err = d.store.SaveChargingStation(ctx, station, record)
	} else {
		err = d.store.SaveEvents(ctx, record)
	}

	if err != nil {
		return fmt.Errorf("dispatch: save: %w", err)
	}

	return nil
}

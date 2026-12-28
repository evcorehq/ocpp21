# events

```go
import "github.com/evcorehq/ocpp21/grpc/events"
```

Package events is the Events API of OCPP 2.1: [Server] sends what the Charging
Stations reported to the CSMS, as the EventsService defined in
[github.com/evcorehq/ocppapi/ocpp21/events] (ADR 0014 and ADR 0015 in
evcorehq/ocpp).

The store saves each domain event with the state change it describes, in its
outbox. The Server reads that outbox through the [Log] port, so it holds no
state: any instance can serve any subscriber, and a subscriber that comes back
goes on after the last event it handled.

[NewEvent] turns a domain event into its proto form. A store that keeps the
proto form uses it when it saves the event.

An embedder that does not use gRPC does not import this package.

## Example

A store turns each domain event into its proto form, and gives it an id.

```go
identity, err := ocpp21j.NewChargingStationIdentity("CS001")
if err != nil {
    fmt.Println(err)

    return
}

event, err := events.NewEvent(domain.Record{
    Identity:   identity,
    Event:      domain.Connected{Subprotocol: "ocpp2.1"},
    ReceivedAt: time.Now(),
})
if err != nil {
    fmt.Println(err)

    return
}

event.EventId = "1"

fmt.Println(event.GetStationId(), event.GetConnected().GetSubprotocol())
```

Output:

```text
CS001 ocpp2.1
```

## Reference

| Name | What it is |
| --- | --- |
| [`NewEvent`](https://pkg.go.dev/github.com/evcorehq/ocpp21/grpc/events#NewEvent) | NewEvent returns the record as an event of the API, without an event id: the log gives it. |
| [`Log`](https://pkg.go.dev/github.com/evcorehq/ocpp21/grpc/events#Log) | Log reads the events that the store saved, in the order it saved them. |
| [`Server`](https://pkg.go.dev/github.com/evcorehq/ocpp21/grpc/events#Server) | Server is the EventsService of OCPP 2.1. |
| [`NewServer`](https://pkg.go.dev/github.com/evcorehq/ocpp21/grpc/events#NewServer) | NewServer returns a Server that sends the events of log. |
| [`ErrInvalidEventId`](https://pkg.go.dev/github.com/evcorehq/ocpp21/grpc/events#ErrInvalidEventId) | ErrInvalidEventId is the error a Log returns when an event id is not one that it gave. |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp21/grpc/events).
This package is part of [`ocpp21`](../../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[Log]: https://pkg.go.dev/github.com/evcorehq/ocpp21/grpc/events#Log
[NewEvent]: https://pkg.go.dev/github.com/evcorehq/ocpp21/grpc/events#NewEvent
[Server]: https://pkg.go.dev/github.com/evcorehq/ocpp21/grpc/events#Server
[github.com/evcorehq/ocppapi/ocpp21/events]: https://pkg.go.dev/github.com/evcorehq/ocppapi/ocpp21/events

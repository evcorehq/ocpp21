# events

```go
import "github.com/evcorehq/ocpp21/events"
```

Package events holds the domain events of the OCPP 2.1 engine.

Almost every fact that a Charging Station reports is one message, and the
message says in the words of the spec what happened. So one event,
[MessageReceived], carries the message and the answer to it, instead of one Go
type for each message ([ADR
0001](https://github.com/evcorehq/ocpp21/blob/main/docs/adr/0001-one-event-per-message.md)).
[Connected] and [Disconnected] tell about the connection, which no message does.
[CallRefused] keeps a message that got a CALLERROR. A store keeps each event as
a [Record].

Proposal: events leave the engine through the outbox of the store, in the same
database transaction as the change they describe, so an event is never lost and
never sent for a change that did not happen ([ADR
0019](https://github.com/evcorehq/ocpp/blob/main/docs/adr/0019-ddd-and-cqrs.md)
in evcorehq/ocpp). The Events API of evcorehq/ocpp reads them there.

## Example

Read a Record of the outbox. A type switch gives the values of each event.

```go
identity, err := ocpp21j.NewChargingStationIdentity("CS001")
if err != nil {
    fmt.Println(err)

    return
}

record := events.Record{
    Identity: identity,
    Event: events.MessageReceived{
        Action:   ocpp21j.ActionHeartbeat,
        Request:  json.RawMessage(`{}`),
        Response: json.RawMessage(`{"currentTime":"2026-12-28T10:00:00Z"}`),
    },
    ReceivedAt: time.Now(),
}

fmt.Println(record.Identity, record.Event.EventName())

switch event := record.Event.(type) {
case events.MessageReceived:
    fmt.Println(string(event.Response))
case events.CallRefused:
    fmt.Println(event.ErrorCode)
default:
    // Connected and Disconnected are of the connection.
}
```

Output:

```text
CS001 Heartbeat
{"currentTime":"2026-12-28T10:00:00Z"}
```

## Reference

| Name | What it is |
| --- | --- |
| [`CallRefused`](https://pkg.go.dev/github.com/evcorehq/ocpp21/events#CallRefused) | CallRefused tells that the CSMS answered a CALL with a CALLERROR, because its payload breaks a rule or because the CSMS does not handle its Action (Part 4, section 4.2.3). |
| [`Connected`](https://pkg.go.dev/github.com/evcorehq/ocpp21/events#Connected) | Connected tells that the Charging Station opened its WebSocket connection (Part 4, section 3). |
| [`Disconnected`](https://pkg.go.dev/github.com/evcorehq/ocpp21/events#Disconnected) | Disconnected tells that the WebSocket connection of the Charging Station closed. |
| [`Event`](https://pkg.go.dev/github.com/evcorehq/ocpp21/events#Event) | Event is a domain event of the OCPP 2.1 engine: a Connected, a Disconnected, a MessageReceived or a CallRefused. |
| [`MessageReceived`](https://pkg.go.dev/github.com/evcorehq/ocpp21/events#MessageReceived) | MessageReceived tells that the Charging Station sent a request and that the CSMS answered it, or that it sent a SEND message. |
| [`Record`](https://pkg.go.dev/github.com/evcorehq/ocpp21/events#Record) | Record is an event with its Charging Station and the time the CSMS received the message that caused it. |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp21/events).
This package is part of [`ocpp21`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[CallRefused]: https://pkg.go.dev/github.com/evcorehq/ocpp21/events#CallRefused
[Connected]: https://pkg.go.dev/github.com/evcorehq/ocpp21/events#Connected
[Disconnected]: https://pkg.go.dev/github.com/evcorehq/ocpp21/events#Disconnected
[MessageReceived]: https://pkg.go.dev/github.com/evcorehq/ocpp21/events#MessageReceived
[Record]: https://pkg.go.dev/github.com/evcorehq/ocpp21/events#Record

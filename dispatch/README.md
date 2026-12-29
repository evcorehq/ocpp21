# dispatch

```go
import "github.com/evcorehq/ocpp21/dispatch"
```

Package dispatch answers the CALLs of OCPP 2.1 Charging Stations on the CSMS
side.

[Dispatcher.HandleCall] takes a CALL and returns the CALLRESULT or the CALLERROR
that answers it. It checks the request against the spec, asks the Decider of the
CSMS for a business answer where the message needs one, saves what the Charging
Station reported together with its event, and only then answers. So an answered
message is never lost.

A Charging Station whose last BootNotificationResponse was not Accepted gets
CALLERROR SecurityError for the messages that it may not send yet (B01.FR.10,
B02.FR.09, B03.FR.07). Such a message leaves no event. [Dispatcher.Sending]
notes the messages that the CSMS asks for, which the station may send in status
Pending. It refuses the CALLs that the CSMS may not send before it accepted the
station (B02.FR.05, B03.FR.03), a scheduled DER control of a type that exists
only as a default control (R04.FR.14), and a ClearChargingProfileRequest that
breaks K10.FR.02 or K10.FR.06.

Any other CALL whose payload breaks a rule, or whose Action has no handler, gets
a CALLERROR and leaves an [events.CallRefused] with its payload. The Charging
Station can discard the message, and the CSMS can still find what it reported.

When the Decider gives no answer, the Dispatcher sends the fallback of [ADR
0017](https://github.com/evcorehq/ocpp/blob/main/docs/adr/0017-decider-fallback-per-message.md)
in evcorehq/ocpp:

- BootNotification: status Pending, with [BootRetryInterval].
- SignCertificate: status Rejected (A02.FR.12).
- TransactionEvent without an idToken: an empty TransactionEventResponse,
  because every field of it is optional.
- TransactionEvent with an idToken of type NoAuthorization, for example a start
  by button: idTokenInfo with status Accepted (C02.FR.02).
- Get15118EVCertificate: status Failed, with an empty exiResponse.
- GetCertificateChainStatus: status Failed for each certificate (M07.FR.02 and
  M07.FR.05), with the current time as nextUpdate.
- GetCertificateStatus: status Failed (M06.FR.04).
- NotifyEVChargingNeeds: status Rejected (K15.FR.04), and NoChargingProfile for
  ISO 15118-20 (K18.FR.04 and K19.FR.04).
- NotifySettlement: an empty NotifySettlementResponse, because every field of it
  is optional.
- OpenPeriodicEventStream: status Rejected (N11.FR.05).
- PullDynamicScheduleUpdate: status Rejected.
- DataTransfer when no Decider is set: status UnknownVendorId (P02.FR.06),
  because the CSMS then implements no vendorId.
- Every other message: CALLERROR InternalError. The Charging Station sends a
  TransactionEvent again (E13).

[Dispatcher.HandleSend] takes a SEND message, which has no answer: the data of a
periodic event stream (use case N11).

The Dispatcher answers every message that the spec lets a Charging Station send.
A CALL whose Action only the CSMS sends gets CALLERROR NotSupported.

## Example

The business decides who may charge, and the Dispatcher does the rest.

```go
package main

import (
    "context"
    "encoding/json"
    "fmt"

    "github.com/evcorehq/ocpp21/decider"
    "github.com/evcorehq/ocpp21/dispatch"
    "github.com/evcorehq/ocpp21/memstore"
    "github.com/evcorehq/ocpp21j"
    "github.com/evcorehq/ocpp21messages/authorize"
)

// smallBusiness accepts one IdToken. A real CSMS implements every method of the
// Decider.
type smallBusiness struct {
    decider.Decider
}

func (smallBusiness) Authorize(
    _ context.Context,
    _ ocpp21j.ChargingStationIdentity,
    request authorize.Request,
) (authorize.Response, error) {
    answer := `{"idTokenInfo":{"status":"Unknown"}}`
    if request.IdToken().IdToken().Value() == "AA00BB11" {
        answer = `{"idTokenInfo":{"status":"Accepted"}}`
    }

    response, err := ocpp21j.DecodeResponse[authorize.Response](
        json.RawMessage(answer),
    )
    if err != nil {
        return authorize.Response{}, fmt.Errorf("authorize: %w", err)
    }

    return response, nil
}

// The business decides who may charge, and the Dispatcher does the rest.
func main() {
    dispatcher := dispatch.New(dispatch.Config{
        Store: memstore.New(), Decider: smallBusiness{Decider: nil},
    })

    identity, err := ocpp21j.NewChargingStationIdentity("CS001")
    if err != nil {
        fmt.Println(err)

        return
    }

    message, err := ocpp21j.Parse([]byte(
        `[2,"19223201","Authorize",` +
            `{"idToken":{"idToken":"AA00BB11","type":"ISO14443"}}]`,
    ))
    if err != nil {
        fmt.Println(err)

        return
    }

    call, ok := message.(ocpp21j.Call)
    if !ok {
        return
    }

    answer, err := dispatcher.HandleCall(context.Background(), identity, call)
    if err != nil {
        fmt.Println(err)

        return
    }

    frame, err := answer.MarshalJSON()
    fmt.Println(string(frame), err)
}
```

Output:

```text
[3,"19223201",{"idTokenInfo":{"status":"Accepted"}}] <nil>
```

## Config

| Field | Type | What it holds |
| --- | --- | --- |
| `Store` | `store.Store` | Store keeps what the Charging Stations report, and the events. |
| `Decider` | `decider.Decider` | Decider gives the business answers of the CSMS. When it is nil, every business answer is the fallback of the spec. |
| `Now` | `func() time.Time` | Now returns the current time of the CSMS. When it is nil, the Dispatcher uses time.Now. |

## Reference

| Name | What it is |
| --- | --- |
| [`CheckResponse`](https://pkg.go.dev/github.com/evcorehq/ocpp21/dispatch#CheckResponse) | CheckResponse returns the faults of payload, the Payload of the CALLRESULT that answers a CALL of the CSMS with the given Action, or nil. |
| [`Config`](https://pkg.go.dev/github.com/evcorehq/ocpp21/dispatch#Config) | Config holds what a Dispatcher needs. |
| [`Dispatcher`](https://pkg.go.dev/github.com/evcorehq/ocpp21/dispatch#Dispatcher) | Dispatcher answers the CALLs of Charging Stations. |
| [`New`](https://pkg.go.dev/github.com/evcorehq/ocpp21/dispatch#New) | New returns a Dispatcher with the given Config. |
| [`BootRetryInterval`](https://pkg.go.dev/github.com/evcorehq/ocpp21/dispatch#BootRetryInterval) | BootRetryInterval is the interval, in seconds, of the BootNotificationResponse with status Pending that the Dispatcher sends when the Decider gives no answer: the time before the Charging Station sends the next BootNotificationRequest (B02.FR.08). |
| [`DeciderTimeout`](https://pkg.go.dev/github.com/evcorehq/ocpp21/dispatch#DeciderTimeout) | DeciderTimeout is how long the Dispatcher waits for an answer of the Decider before it sends the fallback. |
| [`ErrInvalidCall`](https://pkg.go.dev/github.com/evcorehq/ocpp21/dispatch#ErrInvalidCall) | ErrInvalidCall reports a CALL that breaks a rule that the spec gives to the CSMS, beyond the fields of the message. |
| [`ErrNotAccepted`](https://pkg.go.dev/github.com/evcorehq/ocpp21/dispatch#ErrNotAccepted) | ErrNotAccepted reports a CALL that the CSMS may not send, because it has not accepted the Charging Station (B02.FR.05 and B03.FR.03). |
| [`ErrSendRefused`](https://pkg.go.dev/github.com/evcorehq/ocpp21/dispatch#ErrSendRefused) | ErrSendRefused reports a SEND message that the Dispatcher did not take: the CSMS has not accepted the Charging Station, or the Action is not one that a Charging Station sends with a SEND message. |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp21/dispatch).
This package is part of [`ocpp21`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[BootRetryInterval]: https://pkg.go.dev/github.com/evcorehq/ocpp21/dispatch#BootRetryInterval
[Dispatcher.HandleCall]: https://pkg.go.dev/github.com/evcorehq/ocpp21/dispatch#Dispatcher.HandleCall
[Dispatcher.HandleSend]: https://pkg.go.dev/github.com/evcorehq/ocpp21/dispatch#Dispatcher.HandleSend
[Dispatcher.Sending]: https://pkg.go.dev/github.com/evcorehq/ocpp21/dispatch#Dispatcher.Sending
[events.CallRefused]: https://pkg.go.dev/github.com/evcorehq/ocpp21/events#CallRefused

# decider

```go
import "github.com/evcorehq/ocpp21/decider"
```

Package decider holds the Decider port of OCPP 2.1 on the CSMS side.

The engine never invents a business answer. When a message needs one, such as
whether a Charging Station may register or whether an IdToken may charge, the
engine asks the Decider of the CSMS. When the Decider does not answer in time,
package dispatch sends the answer the spec defines for that message, and
CALLERROR InternalError where the spec defines none ([ADR
0017](https://github.com/evcorehq/ocpp/blob/main/docs/adr/0017-decider-fallback-per-message.md)
in evcorehq/ocpp).

The port has one method per message that needs a business answer, named after
the message, with the message types of ocpp21messages. The gRPC client of the
Decider API is in package grpc21/decider of evcorehq/ocpp.

## Example

Give the business answers of a CSMS, here from a list of IdTokens.

```go
package main

import (
    "context"
    "encoding/json"
    "fmt"
    "strings"

    "github.com/evcorehq/ocpp21/decider"
    "github.com/evcorehq/ocpp21/dispatch"
    "github.com/evcorehq/ocpp21/memstore"
    "github.com/evcorehq/ocpp21j"
    "github.com/evcorehq/ocpp21messages/authorize"
    types "github.com/evcorehq/ocpp21types"
)

// allowList accepts the IdTokens of one list, which has them in upper case: an
// IdToken is not case-sensitive. A real Decider implements every
// method. This one embeds the interface, because the example calls only
// Authorize.
type allowList struct {
    decider.Decider

    idTokens map[string]bool
}

// Authorize answers Accepted for an IdToken of the list, and Unknown for any
// other.
func (list allowList) Authorize(
    _ context.Context,
    _ ocpp21j.ChargingStationIdentity,
    request authorize.Request,
) (authorize.Response, error) {
    status := types.AuthorizationStatusEnumTypeUnknown
    if list.idTokens[strings.ToUpper(request.IdToken().IdToken().String())] {
        status = types.AuthorizationStatusEnumTypeAccepted
    }

    info, err := types.NewIdTokenInfoType(types.IdTokenInfoTypeFields{
        Status:              status,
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
        return authorize.Response{}, err
    }

    return authorize.NewResponse(authorize.ResponseFields{
        CertificateStatus:     nil,
        AllowedEnergyTransfer: nil,
        Tariff:                nil,
        IdTokenInfo:           info,
        CustomData:            nil,
    })
}

// Give the business answers of a CSMS, here from a list of IdTokens.
func main() {
    dispatcher := dispatch.New(dispatch.Config{
        Store: memstore.New(),
        Decider: allowList{
            Decider: nil, idTokens: map[string]bool{"04A1B2C3": true},
        },
        Now: nil,
    })

    identity, err := ocpp21j.NewChargingStationIdentity("CS001")
    if err != nil {
        fmt.Println(err)

        return
    }

    for _, frame := range []string{
        `[2,"1","Authorize",` +
            `{"idToken":{"idToken":"04a1b2c3","type":"ISO14443"}}]`,
        `[2,"2","Authorize",` +
            `{"idToken":{"idToken":"FFFFFFFF","type":"ISO14443"}}]`,
    } {
        message, err := ocpp21j.Parse([]byte(frame))
        if err != nil {
            fmt.Println(err)

            return
        }

        call, isCall := message.(ocpp21j.Call)
        if !isCall {
            return
        }

        answer, err := dispatcher.HandleCall(
            context.Background(), identity, call,
        )
        if err != nil {
            fmt.Println(err)

            return
        }

        text, err := json.Marshal(answer)
        if err != nil {
            fmt.Println(err)

            return
        }

        fmt.Println(string(text))
    }
}
```

Output:

```text
[3,"1",{"idTokenInfo":{"status":"Accepted"}}]
[3,"2",{"idTokenInfo":{"status":"Unknown"}}]
```

## Reference

| Name | What it is |
| --- | --- |
| [`Decider`](https://pkg.go.dev/github.com/evcorehq/ocpp21/decider#Decider) | Decider is the port through which the CSMS gives its business answers. |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp21/decider).
This package is part of [`ocpp21`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

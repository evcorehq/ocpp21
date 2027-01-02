# chargingstation

```go
import "github.com/evcorehq/ocpp21/chargingstation"
```

Package chargingstation holds the Charging Station aggregate of OCPP 2.1: the
state that one Charging Station reported and that belongs to the station as a
whole.

It keeps the last BootNotificationRequest and the registration status that the
CSMS answered (use cases B01 to B03), the last status of each connector (G01),
and the last meter values of each EVSE outside a transaction (J01).

The registration status decides which messages the CSMS takes, see
[ChargingStation.MaySend], and which ones it sends, see
[ChargingStation.MayReceive].

## Example

A Charging Station boots, and the CSMS answers Pending. The CSMS takes a
NotifyReportRequest only after it asked for the report.

```go
identity, err := ocpp21j.NewChargingStationIdentity("CS001")
if err != nil {
    fmt.Println(err)

    return
}

request, err := ocpp21j.DecodeRequest[bootnotification.Request](
    json.RawMessage(`{"reason":"PowerUp","chargingStation":
        {"model":"SingleSocketCharger","vendorName":"VendorX"}}`),
)
if err != nil {
    fmt.Println(err)

    return
}

station, err := chargingstation.New(identity).Boot(
    request, types.RegistrationStatusEnumTypePending,
)
if err != nil {
    fmt.Println(err)

    return
}

report := chargingstation.Message{
    Action: ocpp21j.ActionNotifyReport, RequestId: new(int32(1)),
}

fmt.Println(station.MaySend(report))

// The CSMS sends a GetBaseReportRequest, and the station accepts it.
station = station.Trigger(chargingstation.Instruction{
    MessageId: "19223201", Message: report,
})
station, _ = station.Accept("19223201")
fmt.Println(station.MaySend(report))

fmt.Println(station.MayReceive(ocpp21j.ActionRequestStartTransaction))
```

Output:

```text
false
true
false
```

## Reference

| Name | What it is |
| --- | --- |
| [`ChargingStation`](https://pkg.go.dev/github.com/evcorehq/ocpp21/chargingstation#ChargingStation) | ChargingStation is the Charging Station aggregate: one Charging Station, as the CSMS knows it. |
| [`New`](https://pkg.go.dev/github.com/evcorehq/ocpp21/chargingstation#New) | New returns a Charging Station with the given identity that has not sent a BootNotificationRequest yet. |
| [`Connector`](https://pkg.go.dev/github.com/evcorehq/ocpp21/chargingstation#Connector) | Connector is a connector of an EVSE. |
| [`Event`](https://pkg.go.dev/github.com/evcorehq/ocpp21/chargingstation#Event) | Event is a TransactionEventRequest that the Charging Station sent while it had an instruction for it. |
| [`Instruction`](https://pkg.go.dev/github.com/evcorehq/ocpp21/chargingstation#Instruction) | Instruction is a message that the CSMS told the Charging Station to send before or while its registration status is Pending (B02.FR.02). |
| [`Message`](https://pkg.go.dev/github.com/evcorehq/ocpp21/chargingstation#Message) | Message is what decides whether a pending Charging Station may send a message. |
| [`StatusReport`](https://pkg.go.dev/github.com/evcorehq/ocpp21/chargingstation#StatusReport) | StatusReport is a StatusNotificationRequest with the time the CSMS received it. |
| [`ErrInvalidRegistrationStatus`](https://pkg.go.dev/github.com/evcorehq/ocpp21/chargingstation#ErrInvalidRegistrationStatus) | ErrInvalidRegistrationStatus is returned by ChargingStation.Boot when the registration status is not a value of RegistrationStatusEnumType. |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp21/chargingstation).
This package is part of [`ocpp21`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[ChargingStation.MayReceive]: https://pkg.go.dev/github.com/evcorehq/ocpp21/chargingstation#ChargingStation.MayReceive
[ChargingStation.MaySend]: https://pkg.go.dev/github.com/evcorehq/ocpp21/chargingstation#ChargingStation.MaySend

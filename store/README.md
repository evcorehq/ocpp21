# store

```go
import "github.com/evcorehq/ocpp21/store"
```

Package store holds the store port of OCPP 2.1 on the CSMS side.

The engine holds no state in memory between two messages. The in-memory adapter
of the port is in package memstore. The core of the engine implements the port
on the tables of its database ([ADR
0027](https://github.com/evcorehq/ocpp/blob/main/docs/adr/0027-shared-data-model.md)
in evcorehq/ocpp).

Proposal: every key is case-insensitive (Part 2, identifierString, and Part 4,
section 3.1.1), so a store finds "CS001" and "cs001" as the same Charging
Station. A save writes the change and its events in one atomic step; the events
go to an outbox ([ADR
0019](https://github.com/evcorehq/ocpp/blob/main/docs/adr/0019-ddd-and-cqrs.md)
in evcorehq/ocpp).

A Charging Station is small, so the engine loads it, changes it and saves it. A
transaction and a device model can hold thousands of messages, so the engine
only adds to them.

## Example

Load a Charging Station, or start a new one if the store does not know it.

```go
ctx := context.Background()

var stations store.Store = memstore.New()

identity, err := ocpp21j.NewChargingStationIdentity("CS001")
if err != nil {
    fmt.Println(err)

    return
}

station, err := stations.ChargingStation(ctx, identity)
if errors.Is(err, store.ErrNotFound) {
    fmt.Println("first contact")

    station, err = chargingstation.New(identity), nil
}

if err != nil {
    fmt.Println(err)

    return
}

err = stations.SaveChargingStation(ctx, station)
if err != nil {
    fmt.Println(err)

    return
}

station, err = stations.ChargingStation(ctx, identity)
fmt.Println(station.Identity(), err)
```

Output:

```text
first contact
CS001 <nil>
```

## Reference

| Name | What it is |
| --- | --- |
| [`Store`](https://pkg.go.dev/github.com/evcorehq/ocpp21/store#Store) | Store keeps what the Charging Stations reported. |
| [`ErrNotFound`](https://pkg.go.dev/github.com/evcorehq/ocpp21/store#ErrNotFound) | ErrNotFound is returned when the store holds nothing with the given key. |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp21/store).
This package is part of [`ocpp21`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

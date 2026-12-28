# transaction

```go
import "github.com/evcorehq/ocpp21/transaction"
```

Package transaction holds the Transaction aggregate of OCPP 2.1 (functional
block E).

A Charging Station gives a transaction its transactionId and reports it with
TransactionEventRequest messages: Started, any number of Updated, and Ended. The
events can arrive late, more than once and out of order, because a Charging
Station that was offline sends them again (use cases E04, E12 and E13).
[Transaction.Record] takes them in any order.

## Example

A Charging Station that was offline reports the end of a transaction before the
CSMS knows its start.

```go
identity, err := ocpp21j.NewChargingStationIdentity("CS001")
if err != nil {
    fmt.Println(err)

    return
}

event, err := ocpp21j.DecodeRequest[transactionevent.Request](
    json.RawMessage(`{"eventType":"Ended","seqNo":7,"offline":true,
        "timestamp":"2026-12-25T10:00:00Z","triggerReason":"EVDeparted",
        "transactionInfo":{"transactionId":"T1"}}`),
)
if err != nil {
    fmt.Println(err)

    return
}

transactionId := event.TransactionInfo().TransactionId()
current := transaction.New(identity, transactionId).Record(event)

_, started := current.Started()
_, ended := current.Ended()
fmt.Println(current.TransactionId(), started, ended)
```

Output:

```text
T1 false true
```

## Reference

| Name | What it is |
| --- | --- |
| [`Transaction`](https://pkg.go.dev/github.com/evcorehq/ocpp21/transaction#Transaction) | Transaction is the Transaction aggregate: one transaction of one Charging Station, as the CSMS knows it. |
| [`New`](https://pkg.go.dev/github.com/evcorehq/ocpp21/transaction#New) | New returns the transaction transactionId of the Charging Station station, before any event. |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp21/transaction).
This package is part of [`ocpp21`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[Transaction.Record]: https://pkg.go.dev/github.com/evcorehq/ocpp21/transaction#Transaction.Record

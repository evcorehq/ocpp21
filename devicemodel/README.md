# devicemodel

```go
import "github.com/evcorehq/ocpp21/devicemodel"
```

Package devicemodel holds the device model of an OCPP 2.1 Charging Station, as
the station reports it (Part 1, and use cases B07 and B08).

A Charging Station describes itself as Components with Variables. It reports
them in NotifyReportRequest messages, one ReportDataType for each Variable of a
Component. [Model] keeps the last report of each one, and its characteristics
when that report has none.

The names of Components and Variables are case-insensitive: [KeyOf] gives the
same [Key] for "OCPPCommCtrlr" and "ocppcommctrlr".

## Example

A Charging Station reports a Variable, and the model lists it.

```go
request, err := ocpp21j.DecodeRequest[notifyreport.Request](
    json.RawMessage(`{"requestId":1,"seqNo":0,
        "generatedAt":"2026-12-25T10:00:00Z","reportData":[{
        "component":{"name":"OCPPCommCtrlr"},
        "variable":{"name":"HeartbeatInterval"},
        "variableAttribute":[{"value":"300"}]}]}`),
)
if err != nil {
    fmt.Println(err)

    return
}

var model devicemodel.Model

model = model.Report(request.ReportData()...)

const limit = 10

for _, report := range model.Variables("", limit) {
    for _, attribute := range report.VariableAttribute() {
        fmt.Println(devicemodel.KeyOf(report), attribute.Value())
    }
}
```

Output:

```text
ocppcommctrlr////heartbeatinterval/ 300
```

## Reference

| Name | What it is |
| --- | --- |
| [`Key`](https://pkg.go.dev/github.com/evcorehq/ocpp21/devicemodel#Key) | Key names one Variable of one Component of a Charging Station. |
| [`KeyOf`](https://pkg.go.dev/github.com/evcorehq/ocpp21/devicemodel#KeyOf) | KeyOf returns the Key of the Variable that report is about: the name, the instance and the EVSE of the Component, and the name and the instance of the Variable, in lower case. |
| [`Model`](https://pkg.go.dev/github.com/evcorehq/ocpp21/devicemodel#Model) | Model is the device model of one Charging Station. |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp21/devicemodel).
This package is part of [`ocpp21`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[KeyOf]: https://pkg.go.dev/github.com/evcorehq/ocpp21/devicemodel#KeyOf
[Key]: https://pkg.go.dev/github.com/evcorehq/ocpp21/devicemodel#Key
[Model]: https://pkg.go.dev/github.com/evcorehq/ocpp21/devicemodel#Model

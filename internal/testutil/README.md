# testutil

```go
import "github.com/evcorehq/ocpp21/internal/testutil"
```

Only this module can import this package.

Package testutil holds what the functional tests of several packages use.

[Payload] reads the sample payloads of testdata/payloads: one with every field
of the spec and one with only the required fields. The tests compare what the
module writes with these samples.

## Reference

| Name | What it is |
| --- | --- |
| [`CheckJSON`](https://pkg.go.dev/github.com/evcorehq/ocpp21/internal/testutil#CheckJSON) | CheckJSON fails the test unless got and want are the same JSON value. |
| [`Identity`](https://pkg.go.dev/github.com/evcorehq/ocpp21/internal/testutil#Identity) | Identity returns the Charging Station identity with the given value. |
| [`NoError`](https://pkg.go.dev/github.com/evcorehq/ocpp21/internal/testutil#NoError) | NoError stops the test when err is an error. |
| [`Request`](https://pkg.go.dev/github.com/evcorehq/ocpp21/internal/testutil#Request) | Request returns the request of the spec in the JSON text. |
| [`Response`](https://pkg.go.dev/github.com/evcorehq/ocpp21/internal/testutil#Response) | Response returns the response of the spec in the JSON text. |
| [`Sample`](https://pkg.go.dev/github.com/evcorehq/ocpp21/internal/testutil#Sample) | Sample is the payload of a message. |
| [`Payload`](https://pkg.go.dev/github.com/evcorehq/ocpp21/internal/testutil#Payload) | Payload returns the sample of the message, such as "ResetRequest". |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp21/internal/testutil).
This package is part of [`ocpp21`](../../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[Payload]: https://pkg.go.dev/github.com/evcorehq/ocpp21/internal/testutil#Payload

# decider

```go
import "github.com/evcorehq/ocpp21/grpc/decider"
```

Package decider is the Decider client of OCPP 2.1. [Client] implements the
Decider port, package [github.com/evcorehq/ocpp21/decider], by calling the
DeciderService of the CSMS over gRPC, defined in
[github.com/evcorehq/ocppapi/ocpp21/decider] (ADR 0016 in evcorehq/ocpp).

The client converts each request to its proto, and each proto answer back to the
values of ocpp21messages, checked against the spec. It returns an error when the
CSMS gives no answer: the call fails, ctx ends, or the answer breaks a rule of
the spec ([ErrInvalidAnswer]). The caller then sends the spec fallback (ADR 0017
in evcorehq/ocpp). The client itself never invents an answer, sets no deadline
and retries nothing: the caller gives ctx a deadline below the Charging
Station's own timeout.

An embedder that does not use gRPC does not import this package.

## Example

The engine connects to the DeciderService of the CSMS and uses the Client as its
Decider port.

```go
conn, err := grpc.NewClient(
    "csms.example:50051",
    grpc.WithTransportCredentials(
        credentials.NewClientTLSFromCert(nil, ""), // the host's authorities
    ),
)
if err != nil {
    fmt.Println(err)

    return
}

defer func() { _ = conn.Close() }()

var csms port.Decider = decider.NewClient(
    pb.NewDeciderServiceClient(conn),
)

fmt.Printf("%T\n", csms)
```

Output:

```text
*decider.Client
```

## Reference

| Name | What it is |
| --- | --- |
| [`Client`](https://pkg.go.dev/github.com/evcorehq/ocpp21/grpc/decider#Client) | Client asks the DeciderService of the CSMS. |
| [`NewClient`](https://pkg.go.dev/github.com/evcorehq/ocpp21/grpc/decider#NewClient) | NewClient returns a Client that calls service, for example pb.NewDeciderServiceClient(connection). |
| [`ErrInvalidAnswer`](https://pkg.go.dev/github.com/evcorehq/ocpp21/grpc/decider#ErrInvalidAnswer) | ErrInvalidAnswer reports an answer of the CSMS that breaks a rule of the spec. |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp21/grpc/decider).
This package is part of [`ocpp21`](../../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[Client]: https://pkg.go.dev/github.com/evcorehq/ocpp21/grpc/decider#Client
[ErrInvalidAnswer]: https://pkg.go.dev/github.com/evcorehq/ocpp21/grpc/decider#ErrInvalidAnswer
[github.com/evcorehq/ocpp21/decider]: https://pkg.go.dev/github.com/evcorehq/ocpp21/decider
[github.com/evcorehq/ocppapi/ocpp21/decider]: https://pkg.go.dev/github.com/evcorehq/ocppapi/ocpp21/decider

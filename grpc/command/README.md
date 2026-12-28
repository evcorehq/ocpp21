# command

```go
import "github.com/evcorehq/ocpp21/grpc/command"
```

Package command is the Command API of OCPP 2.1: [Server] implements the
CommandService defined in [github.com/evcorehq/ocppapi/ocpp21/command] (ADR 0014
and ADR 0015 in evcorehq/ocpp).

Each operation sends one message of the CSMS to a connected Charging Station.
The Server checks the request against the spec, sends the CALL through the
[Caller] port, checks the CALLRESULT and returns it as typed data. It sends
nothing on its own.

The package reference also explains:

- [Errors](https://pkg.go.dev/github.com/evcorehq/ocpp21/grpc/command#hdr-Errors)

## Example

The core serves the CommandService of OCPP 2.1. The Caller sends each CALL on
the open session of the Charging Station and returns the answer.

```go
// Put the sessions of the core here. A nil Caller serves no command.
var caller command.Caller

server := grpc.NewServer()
pb.RegisterCommandServiceServer(server, command.NewServer(caller))

name := pb.CommandService_ServiceDesc.ServiceName
_, served := server.GetServiceInfo()[name]
fmt.Println(served)
```

Output:

```text
true
```

## Reference

| Name | What it is |
| --- | --- |
| [`Caller`](https://pkg.go.dev/github.com/evcorehq/ocpp21/grpc/command#Caller) | Caller sends a CALL to a connected Charging Station and waits for its answer. |
| [`Server`](https://pkg.go.dev/github.com/evcorehq/ocpp21/grpc/command#Server) | Server is the CommandService of OCPP 2.1. |
| [`NewServer`](https://pkg.go.dev/github.com/evcorehq/ocpp21/grpc/command#NewServer) | NewServer returns a Server that sends each command through caller. |
| [`ErrNotConnected`](https://pkg.go.dev/github.com/evcorehq/ocpp21/grpc/command#ErrNotConnected) | ErrNotConnected is the error a Caller returns when the Charging Station has no open connection. |
| [`ErrNoAnswer`](https://pkg.go.dev/github.com/evcorehq/ocpp21/grpc/command#ErrNoAnswer) | ErrNoAnswer is the error a Caller returns when the Charging Station sent no answer in time (Part 4, section 4.1.1). |
| [`ErrInvalidCall`](https://pkg.go.dev/github.com/evcorehq/ocpp21/grpc/command#ErrInvalidCall) | ErrInvalidCall is the error a Caller returns when it refuses to send the CALL, because a value in it breaks the spec. |
| [`ErrNotAccepted`](https://pkg.go.dev/github.com/evcorehq/ocpp21/grpc/command#ErrNotAccepted) | ErrNotAccepted is the error a Caller returns when it refuses to send the CALL, because the CSMS has not accepted the Charging Station (B02.FR.05 and B03.FR.03). |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp21/grpc/command).
This package is part of [`ocpp21`](../../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[Caller]: https://pkg.go.dev/github.com/evcorehq/ocpp21/grpc/command#Caller
[Server]: https://pkg.go.dev/github.com/evcorehq/ocpp21/grpc/command#Server
[github.com/evcorehq/ocppapi/ocpp21/command]: https://pkg.go.dev/github.com/evcorehq/ocppapi/ocpp21/command

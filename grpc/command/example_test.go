//go:build !functional && !integration

package command_test

import (
	"fmt"

	"github.com/evcorehq/ocpp21/grpc/command"
	pb "github.com/evcorehq/ocppapi/ocpp21/command"
	"google.golang.org/grpc"
)

// The core serves the CommandService of OCPP 2.1. The Caller sends each
// CALL on the open session of the Charging Station and returns the answer.
func ExampleNewServer() {
	// Put the sessions of the core here. A nil Caller serves no command.
	var caller command.Caller

	server := grpc.NewServer()
	pb.RegisterCommandServiceServer(server, command.NewServer(caller))

	name := pb.CommandService_ServiceDesc.ServiceName
	_, served := server.GetServiceInfo()[name]
	fmt.Println(served)
	// Output: true
}

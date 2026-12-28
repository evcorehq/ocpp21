//go:build !functional && !integration

package decider_test

import (
	"fmt"

	port "github.com/evcorehq/ocpp21/decider"
	"github.com/evcorehq/ocpp21/grpc/decider"
	pb "github.com/evcorehq/ocppapi/ocpp21/decider"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
)

// The engine connects to the DeciderService of the CSMS and uses the Client
// as its Decider port.
func ExampleNewClient() {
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
	// Output: *decider.Client
}

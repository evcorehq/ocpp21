//go:build !functional && !integration

package credentials_test

import (
	"fmt"

	"github.com/evcorehq/ocpp21/credentials"
	"github.com/evcorehq/ocpp21/session"
)

// Follow the changes of credentials that the CALLs of the CSMS make.
func ExampleSending() {
	var (
		config session.Config    // the store, the sender and the handler
		store  credentials.Store // the database of the core
	)

	config.Sending = credentials.Sending(store)
	config.Answered = credentials.Answered(store)

	fmt.Println(config.Sending != nil, config.Answered != nil)
	// Output:
	// true true
}

// Package command will hold the gRPC server of the OCPP 2.1 Command API:
// the messages that a CSMS initiates, such as RequestStartTransaction and
// SetVariables, with the spec's message names (decision D4).
//
// The package is empty in M0. The proto lives in evcorehq/ocppapi; the
// server comes in M5. An embedder that does not serve gRPC never imports
// this package.
package command

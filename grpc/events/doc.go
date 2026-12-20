// Package events will hold the gRPC server of the OCPP 2.1 Events API: the
// domain events of the engine, as a stream for the CSMS.
//
// The package is empty in M0. The proto lives in evcorehq/ocppapi; the
// server comes in M5. An embedder that does not serve gRPC never imports
// this package.
package events

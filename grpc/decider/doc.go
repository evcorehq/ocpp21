// Package decider will hold the gRPC client of the OCPP 2.1 Decider API:
// an adapter of the Decider port that asks the Decider service of the CSMS
// (decision D7).
//
// The package is empty in M0. The proto lives in evcorehq/ocppapi; the
// client comes in M5. An embedder that does not use gRPC never imports this
// package.
package decider

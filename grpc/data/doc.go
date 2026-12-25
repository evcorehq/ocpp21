// Package data serves the Data API of OCPP 2.1 over gRPC: the DataService
// of [github.com/evcorehq/ocppapi/ocpp21/data].
//
// [Server] reads the state that the engine stored through the [Reader] port,
// and changes nothing. GetChargingStation gives the last boot, the status of
// each connector and the newest meter values of each EVSE. GetTransaction
// gives one transaction with its events, ListTransactions the transactions of
// a Charging Station, the newest first, and ListVariables its device model.
//
// Package memstore implements the port in memory. The core of the evcore OCPP
// engine (github.com/evcorehq/ocpp) implements it on PostgreSQL. An embedder
// that does not use gRPC does not import this package.
package data

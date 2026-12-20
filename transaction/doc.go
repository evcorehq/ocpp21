// Package transaction holds the Transaction aggregate of OCPP 2.1 on the
// CSMS side.
//
// Proposal: a transaction is identified by its Charging Station and its
// transactionId, and it changes with each TransactionEventRequest
// (functional block E). The aggregate keeps the highest seqNo it has seen
// and whether an event of type Ended has arrived. The spec makes seqNo an
// "Incremental sequence number, helps with determining if all messages of a
// transaction have been received", so the aggregate records it and does not
// refuse an event for it. The M0 ADR confirms the aggregate before the first
// message handler uses it.
//
// The package imports only the standard library and the OCPP 2.1 primitive
// libraries. It knows no SQL, gRPC, queue or WebSocket.
package transaction

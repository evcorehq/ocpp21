// Package chargingstation holds the Charging Station aggregate of OCPP 2.1
// on the CSMS side.
//
// Proposal: the aggregate holds what the CSMS learns about a Charging
// Station at the protocol level: its identity (Part 4, section 3.1.1), the
// ChargingStationType it sent in its last BootNotificationRequest, and the
// registration status the CSMS answered (use cases B01 to B03). The M0 ADR
// confirms the aggregate before the first message handler uses it.
//
// The package imports only the standard library and the OCPP 2.1 primitive
// libraries. It knows no SQL, gRPC, queue or WebSocket.
package chargingstation

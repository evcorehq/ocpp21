// Package dispatch answers the CALLs of OCPP 2.1 Charging Stations on the
// CSMS side.
//
// [Dispatcher.HandleCall] takes a CALL and returns the CALLRESULT or the
// CALLERROR that answers it. It checks the request against the spec, asks the
// Decider of the CSMS for a business answer where the message needs one,
// saves what the Charging Station reported together with its event, and only
// then answers. So an answered message is never lost.
//
// A Charging Station whose last BootNotificationResponse was not Accepted gets
// CALLERROR SecurityError for the messages that it may not send yet (B01.FR.10,
// B02.FR.09, B03.FR.07). [Dispatcher.Sending] notes the messages that the CSMS
// asks for, which the station may send in status Pending. It refuses the CALLs
// that the CSMS may not send before it accepted the station (B02.FR.05,
// B03.FR.03).
//
// When the Decider gives no answer, the Dispatcher sends the fallback of ADR
// 0017 in evcorehq/ocpp:
//
//   - BootNotification: status Pending, with [BootRetryInterval].
//   - SignCertificate: status Rejected (A02.FR.12).
//   - TransactionEvent without an idToken: an empty TransactionEventResponse,
//     because every field of it is optional.
//   - Every other message: CALLERROR InternalError. The Charging Station sends
//     a TransactionEvent again (E13).
//
// Proposal: the messages of the functional blocks that the engine does not
// have yet, Smart Charging (K) and ISO 15118 certificate management (M), get
// CALLERROR NotSupported.
package dispatch

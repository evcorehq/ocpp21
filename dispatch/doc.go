// Package dispatch answers the CALLs of OCPP 2.1 Charging Stations on the CSMS
// side.
//
// [Dispatcher.HandleCall] takes a CALL and returns the CALLRESULT or the
// CALLERROR that answers it. It checks the request against the spec, asks the
// Decider of the CSMS for a business answer where the message needs one, saves
// what the Charging Station reported together with its event, and only then
// answers. So an answered message is never lost.
//
// A Charging Station whose last BootNotificationResponse was not Accepted gets
// CALLERROR SecurityError for the messages that it may not send yet (B01.FR.10,
// B02.FR.09, B03.FR.07). Such a message leaves no event. [Dispatcher.Sending]
// notes the messages that the CSMS asks for, which the station may send in
// status Pending. It refuses the CALLs that the CSMS may not send before it
// accepted the station (B02.FR.05, B03.FR.03), a scheduled DER control of a
// type that exists only as a default control (R04.FR.14), and a
// ClearChargingProfileRequest that breaks K10.FR.02 or K10.FR.06.
//
// Any other CALL whose payload breaks a rule, or whose Action has no handler,
// gets a CALLERROR and leaves an [events.CallRefused] with its payload. The
// Charging Station can discard the message, and the CSMS can still find what
// it reported.
//
// When the Decider gives no answer, the Dispatcher sends the fallback of [ADR
// 0017] in evcorehq/ocpp:
//
//   - BootNotification: status Pending, with [BootRetryInterval].
//   - SignCertificate: status Rejected (A02.FR.12).
//   - TransactionEvent without an idToken: an empty TransactionEventResponse,
//     because every field of it is optional.
//   - TransactionEvent with an idToken of type NoAuthorization, for example a
//     start by button: idTokenInfo with status Accepted (C02.FR.02).
//   - Get15118EVCertificate: status Failed, with an empty exiResponse.
//   - GetCertificateChainStatus: status Failed for each certificate (M07.FR.02
//     and M07.FR.05), with the current time as nextUpdate.
//   - GetCertificateStatus: status Failed (M06.FR.04).
//   - NotifyEVChargingNeeds: status Rejected (K15.FR.04), and NoChargingProfile
//     for ISO 15118-20 (K18.FR.04 and K19.FR.04).
//   - NotifySettlement: an empty NotifySettlementResponse, because every field
//     of it is optional.
//   - OpenPeriodicEventStream: status Rejected (N11.FR.05).
//   - PullDynamicScheduleUpdate: status Rejected.
//   - DataTransfer when no Decider is set: status UnknownVendorId (P02.FR.06),
//     because the CSMS then implements no vendorId.
//   - Every other message: CALLERROR InternalError. The Charging Station sends
//     a TransactionEvent again (E13).
//
// [Dispatcher.HandleSend] takes a SEND message, which has no answer: the data
// of a periodic event stream (use case N11).
//
// The Dispatcher answers every message that the spec lets a Charging Station
// send. A CALL whose Action only the CSMS sends gets CALLERROR NotSupported.
//
// [ADR 0017]: https://github.com/evcorehq/ocpp/blob/main/docs/adr/0017-decider-fallback-per-message.md
package dispatch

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
// notes the messages that the CSMS asks for, and [Dispatcher.Answered] that the
// station accepted to send them. The station may then send them in status
// Pending, and no more often than the CSMS asked for. [Dispatcher.Discard] ends
// the note of a CALL that never went out. Sending refuses the CALLs that the
// CSMS may not send before it accepted the station (B02.FR.05, B03.FR.03), and
// the CALLs that break a rule of the next section.
//
// [CheckAnswer] finds an answer of the station that belongs to other variables
// or monitors than the request of the CSMS.
//
// Any other CALL whose payload breaks a rule, or whose Action has no handler,
// gets a CALLERROR and leaves an [events.CallRefused] with its payload. The
// Charging Station can discard the message, and the CSMS can still find what
// it reported.
//
// # Rules for the CALLs of the CSMS
//
// The JSON schemas and the field rules are the work of
// github.com/evcorehq/ocpp21j and github.com/evcorehq/ocpp21messages.
// [Dispatcher.Sending] applies them, also to the normal message in a signed
// one, and refuses a message that the CSMS does not send. It adds the rules
// that the use cases of Part 2 give to the CSMS, where the request alone shows
// that it breaks them.
// It then returns [ErrInvalidCall] with the field and the ID of the rule:
//
//   - AdjustPeriodicEventStream: N14.FR.01.
//   - ChangeTransactionTariff and SetDefaultTariff: a currency code of ISO
//     4217, and a description that obeys the rules of SetDisplayMessage.
//   - CertificateSigned and InstallCertificate: A00.FR.507. The certificate
//     must be PEM encoded. The Charging Station verifies its content.
//   - ClearChargingProfile: K10.FR.02 and K10.FR.06.
//   - ClearDERControl and GetDERControl: controlType must not be
//     PowerMonitoringMustTrip (errata 2026-09, item 2.30).
//   - CustomerInformation: N09.FR.04, N09.FR.09 and N10.FR.08.
//   - GetChargingProfiles: K09.FR.03.
//   - GetLog: N01.FR.27 and N01.FR.28, for an upload over HTTP, and a
//     remoteLocation that is a URL.
//   - PublishFirmware: a location that is a URI, and an MD5 checksum of
//     32 hexadecimal digits.
//   - RequestStartTransaction: F01.FR.11 and F02.FR.19, and the rules of
//     SetChargingProfile for its charging profile.
//   - SendLocalList: D01.FR.18, and C01.FR.17 for the languages and the
//     personal message of an idTokenInfo.
//   - SetChargingProfile: K01.FR.03, 16, 22, 31, 35, 38, 40, 41, 60, 63, 73,
//     111, 122, 126, 143 and 145, K04.FR.03, K28.FR.01 and K28.FR.04. For
//     bidirectional charging also Q03.FR.02, Q07.FR.02, Q07.FR.03, Q08.FR.01,
//     Q08.FR.02, Q10.FR.01 and the limits per operation mode of section Q 2.2
//     (V2X.05, V2X.07 and V2X.09). Only a TxProfile has a transactionId
//     (Datatypes, section 2.17). An absolutePriceSchedule has a currency code
//     of ISO 4217, a language code and a URN as priceAlgorithm. A digestValue
//     is base64 encoded (Datatypes, sections 2.1 and 2.19). A
//     chargingSchedule may have an absolutePriceSchedule or a
//     priceLevelSchedule, and not both (K17.FR.19, K18.FR.07 and K19.FR.07).
//   - SetDERControl: R04.FR.12, 14, 16 and 50 to 56. The spec treats
//     pctMaxDischargePower as required (errata 2026-09, item 2.28), and
//     controlType must not be PowerMonitoringMustTrip (item 2.30). A scheduled
//     control must have startTime and duration (Datatypes, section 2.37, and
//     errata 2026-09, item 6.2.64). Only a VoltVar curve has
//     reactivePowerParams (Datatypes, section 2.82).
//   - SetDisplayMessage: O01.FR.17 and O02.FR.12. The language is a tag of RFC
//     5646, such as "en-US". A message with format URI has a URI as content.
//   - SetNetworkProfile: an ocppCsmsUrl that is a URL of RFC 3986 with a host
//     and the scheme ws or wss, and an identity that a station can connect with
//     (Part 4, section 3.1.1). The URL has no user and no fragment (RFC 6455,
//     section 3). A preferred network has five or six digits (Datatypes,
//     section 2.6).
//   - SetVariableMonitoring: N11.FR.09.
//   - SetVariables: B05.FR.13. An Identity is one that a station can connect
//     with (Part 4, section 3.1.1).
//   - TriggerMessage: F06.FR.13 and F06.FR.20.
//   - UpdateDynamicSchedule: V2X.07.
//   - UnpublishFirmware: an MD5 checksum of 32 hexadecimal digits.
//   - UpdateFirmware: L01.FR.09 and L01.FR.11, when only one of signature and
//     signingCertificate is set, and A00.FR.507. Its location is a URI, and
//     its signature is base64 encoded.
//
// A rule that depends on the state of the station, such as the number of
// phases or the values of its variables, is the work of the CSMS. Sending lets
// a CALL through that breaks one, for example:
//
//   - K01.FR.34: no more than one schedule in a TxProfile before the station
//     sent a NotifyEVChargingNeedsRequest for the transaction.
//   - B05.FR.11, B06.FR.05, B08.FR.06 and N06.FR.04: no more items in one
//     request than the variable ItemsPerMessage of that request allows.
//   - B09.FR.21: no SetVariables for a NetworkConfiguration that is in the
//     NetworkConfigurationPriority of the station.
//
// # Rules for the answers of the Decider
//
// An answer that breaks a rule of the spec counts as no answer:
//
//   - Authorize: for a request with a contract certificate, certificateStatus
//     and idTokenInfo.status must go together (C07.FR.13 to C07.FR.17). Status
//     NotAtThisLocation has no evseId (C01.FR.22). A tariff has no validFrom
//     (I08.FR.09). The languages, the personal message and the tariff obey
//     the rules of SendLocalList and SetDefaultTariff.
//   - Get15118EVCertificate: status Accepted needs remainingContracts for a
//     request with maximumContractCertificateChains (M01.FR.04). The
//     exiResponse is base64 encoded.
//   - GetCertificateChainStatus: one entry for each certificate of the request,
//     with its certificateHashData and source (M07.FR.08). Source CRL has no
//     status Unknown (M07.FR.05 to M07.FR.07).
//   - GetCertificateStatus: the ocspResult is an OCSPResponse (M06.FR.08 and
//     M06.FR.09). Status Accepted needs one with a certificate status
//     (M06.FR.04). The Dispatcher does not verify its content.
//   - NotifyEVChargingNeeds: no status NoChargingProfile in an ISO 15118-2
//     session, which needs Rejected (K15.FR.04 and K17.FR.04). A request with
//     an energy transfer or a field that OCPP 2.1 added for ISO 15118-20 is
//     not of such a session, also without a controlMode.
//   - NotifySettlement: a receiptUrl that is a URL.
//   - PullDynamicScheduleUpdate: status Accepted needs a limit or a setpoint
//     (K28.FR.07), and a value of L2 or L3 needs the one of L1 (V2X.07).
//   - TransactionEvent: a request with an idToken needs an idTokenInfo
//     (E01.FR.12), with status Accepted for type NoAuthorization (C02.FR.02).
//     Its texts obey the rules of Authorize. An updatedPersonalMessageExtra
//     needs an updatedPersonalMessage, which has the default language
//     (I06.FR.02).
//   - VatNumberValidation: the vatNumber and the evseId of the request
//     (C18.FR.10).
//
// # No answer of the Decider
//
// When the Decider gives no answer, the Dispatcher sends the fallback of [ADR
// 0017] in evcorehq/ocpp. [Dispatcher.HandleCall] also returns the error of the
// Decider, unless no Decider is set:
//
//   - BootNotification: status Pending, with [BootRetryInterval].
//   - SignCertificate: status Rejected (A02.FR.12).
//   - TransactionEvent without an idToken: an empty TransactionEventResponse,
//     because every field of it is optional.
//   - TransactionEvent with an idToken of type NoAuthorization, for example a
//     start by button: idTokenInfo with status Accepted (C02.FR.02), and the
//     other fields of the answer.
//   - Get15118EVCertificate: status Failed, with an empty exiResponse.
//   - GetCertificateChainStatus: status Failed for each certificate (M07.FR.02
//     and M07.FR.05), with the current time as nextUpdate.
//   - GetCertificateStatus: status Failed (M06.FR.04).
//   - NotifyEVChargingNeeds: status Rejected (K15.FR.04), and NoChargingProfile
//     for ISO 15118-20 (K18.FR.04 and K19.FR.04), which shows in the energy
//     transfer or in a field that OCPP 2.1 added for it.
//   - NotifySettlement: an empty NotifySettlementResponse, because every field
//     of it is optional.
//   - OpenPeriodicEventStream: status Rejected (N11.FR.05).
//   - PullDynamicScheduleUpdate: status Rejected.
//   - DataTransfer when no Decider is set: status UnknownVendorId (P02.FR.06),
//     because the CSMS then implements no vendorId.
//   - Every other message: CALLERROR InternalError. The Charging Station sends
//     a TransactionEvent again (E13).
//
// # Other messages
//
// [Dispatcher.HandleSend] takes a SEND message, which has no answer: the data
// of a periodic event stream (use case N11).
//
// The Dispatcher answers every message that the spec lets a Charging Station
// send. A CALL whose Action only the CSMS sends gets CALLERROR NotSupported.
//
// [ADR 0017]: https://github.com/evcorehq/ocpp/blob/main/docs/adr/0017-decider-fallback-per-message.md
package dispatch

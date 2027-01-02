// Package credentials follows the changes of the password and of the security
// profile of a Charging Station that the CSMS makes over OCPP (Part 2, use
// cases A01 and A05).
//
// The CSMS sets the password with SetVariables, on the Variable
// BasicAuthPassword of the Component SecurityCtrlr. It sets a higher security
// profile with SetNetworkProfile, which the station uses once it connects with
// the new network profile. That network profile can also hold a password of its
// own (B09.FR.14). SetVariables can set both values of a network profile too,
// on the Component NetworkConfiguration, whose instance is the
// configurationSlot. Only these Variables count: one of the same name with an
// instance, in a Component of an EVSE, or in SecurityCtrlr with an instance, is
// another value.
// So the [Store] keeps a password for each slot. A SetNetworkProfile without a
// password takes the one of its slot away.
//
// The CSMS and the station must agree on which credentials are right, also when
// an answer is lost. So a change has two steps:
//
//  1. [Sending] stores the change in the [Store], under the message ID of the
//     CALL, before the CALL goes out.
//  2. [Answered] reads the answer. Accepted ends the change of the password of
//     SecurityCtrlr, and the removal of the password of a slot, with
//     Store.Accept. An accepted password of a slot ends the older ones of
//     that slot with Store.AcceptBasicAuthPassword. A refusal ends a change
//     with Store.Discard.
//
// Until the second step the change is open: the station may use the old or
// the new password. RebootRequired, a new password in a network profile that
// the station accepted, and no answer at all leave it open. The connection of
// the station then shows which password it has.
//
// The package keeps only a hash of a password (A01.FR.08), and never puts a
// password in an error (A01.FR.09).
package credentials

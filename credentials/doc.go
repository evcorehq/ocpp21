// Package credentials follows the changes of the password and of the security
// profile of a Charging Station that the CSMS makes over OCPP (Part 2, use
// cases A01 and A05).
//
// The CSMS sets the password with SetVariables, on the Variable
// BasicAuthPassword of the Component SecurityCtrlr. It sets a higher security
// profile with SetNetworkProfile, which the station uses once it connects with
// the new network profile. The CSMS and the station must then agree on which
// credentials are right, also when an answer is lost. So a change has two
// steps:
//
//  1. [Sending] stores the change in the [Store], under the message ID of the
//     CALL, before the CALL goes out.
//  2. [Answered] reads the answer. Accepted ends the change with
//     Store.Accept, and a refusal with Store.Discard.
//
// Until the second step the change is open: the station may use the old or
// the new password. RebootRequired and no answer at all leave it open. The
// connection of the station then shows which password it has.
//
// The package keeps only a hash of a password (A01.FR.08), and never puts a
// password in an error (A01.FR.09).
package credentials

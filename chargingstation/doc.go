// Package chargingstation holds the Charging Station aggregate of OCPP 2.1:
// the state that one Charging Station reported and that belongs to the station
// as a whole.
//
// It keeps the last BootNotificationRequest and the registration status that
// the CSMS answered (use cases B01 to B03), the last status of each connector
// (G01), and the newest meter values of each EVSE outside a transaction (J01).
//
// The registration status decides which messages the CSMS takes, see
// [ChargingStation.MaySend], and which ones it sends, see
// [ChargingStation.MayReceive].
package chargingstation

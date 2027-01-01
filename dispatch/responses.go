package dispatch

import (
	"encoding/json"

	"github.com/evcorehq/ocpp21j"
	"github.com/evcorehq/ocpp21messages/adjustperiodiceventstream"
	"github.com/evcorehq/ocpp21messages/afrrsignal"
	"github.com/evcorehq/ocpp21messages/cancelreservation"
	"github.com/evcorehq/ocpp21messages/certificatesigned"
	"github.com/evcorehq/ocpp21messages/changeavailability"
	"github.com/evcorehq/ocpp21messages/changetransactiontariff"
	"github.com/evcorehq/ocpp21messages/clearcache"
	"github.com/evcorehq/ocpp21messages/clearchargingprofile"
	"github.com/evcorehq/ocpp21messages/cleardercontrol"
	"github.com/evcorehq/ocpp21messages/cleardisplaymessage"
	"github.com/evcorehq/ocpp21messages/cleartariffs"
	"github.com/evcorehq/ocpp21messages/clearvariablemonitoring"
	"github.com/evcorehq/ocpp21messages/costupdated"
	"github.com/evcorehq/ocpp21messages/customerinformation"
	"github.com/evcorehq/ocpp21messages/datatransfer"
	"github.com/evcorehq/ocpp21messages/deletecertificate"
	"github.com/evcorehq/ocpp21messages/getbasereport"
	"github.com/evcorehq/ocpp21messages/getchargingprofiles"
	"github.com/evcorehq/ocpp21messages/getcompositeschedule"
	"github.com/evcorehq/ocpp21messages/getdercontrol"
	"github.com/evcorehq/ocpp21messages/getdisplaymessages"
	"github.com/evcorehq/ocpp21messages/getinstalledcertificateids"
	"github.com/evcorehq/ocpp21messages/getlocallistversion"
	"github.com/evcorehq/ocpp21messages/getlog"
	"github.com/evcorehq/ocpp21messages/getmonitoringreport"
	"github.com/evcorehq/ocpp21messages/getperiodiceventstream"
	"github.com/evcorehq/ocpp21messages/getreport"
	"github.com/evcorehq/ocpp21messages/gettariffs"
	"github.com/evcorehq/ocpp21messages/gettransactionstatus"
	"github.com/evcorehq/ocpp21messages/getvariables"
	"github.com/evcorehq/ocpp21messages/installcertificate"
	"github.com/evcorehq/ocpp21messages/notifyallowedenergytransfer"
	"github.com/evcorehq/ocpp21messages/notifywebpaymentstarted"
	"github.com/evcorehq/ocpp21messages/publishfirmware"
	"github.com/evcorehq/ocpp21messages/requestbatteryswap"
	"github.com/evcorehq/ocpp21messages/requeststarttransaction"
	"github.com/evcorehq/ocpp21messages/requeststoptransaction"
	"github.com/evcorehq/ocpp21messages/reservenow"
	"github.com/evcorehq/ocpp21messages/reset"
	"github.com/evcorehq/ocpp21messages/sendlocallist"
	"github.com/evcorehq/ocpp21messages/setchargingprofile"
	"github.com/evcorehq/ocpp21messages/setdefaulttariff"
	"github.com/evcorehq/ocpp21messages/setdercontrol"
	"github.com/evcorehq/ocpp21messages/setdisplaymessage"
	"github.com/evcorehq/ocpp21messages/setmonitoringbase"
	"github.com/evcorehq/ocpp21messages/setmonitoringlevel"
	"github.com/evcorehq/ocpp21messages/setnetworkprofile"
	"github.com/evcorehq/ocpp21messages/setvariablemonitoring"
	"github.com/evcorehq/ocpp21messages/setvariables"
	"github.com/evcorehq/ocpp21messages/triggermessage"
	"github.com/evcorehq/ocpp21messages/unlockconnector"
	"github.com/evcorehq/ocpp21messages/unpublishfirmware"
	"github.com/evcorehq/ocpp21messages/updatedynamicschedule"
	"github.com/evcorehq/ocpp21messages/updatefirmware"
	"github.com/evcorehq/ocpp21messages/useprioritycharging"
)

// CheckResponse returns the faults of payload, the Payload of the CALLRESULT
// that answers a CALL of the CSMS with the given Action, or nil. It
// returns nil for an Action that the CSMS does not send. action may be the one of
// a signed CALL, such as Reset-Signed. The payload is the normal one.
func CheckResponse(action ocpp21j.Action, payload json.RawMessage) error {
	check, ok := responseChecks()[unsigned(action)]
	if !ok {
		return nil
	}

	return check(payload)
}

// responseChecks returns the check of the response to each Action that
// the CSMS sends.
func responseChecks() map[ocpp21j.Action]func(json.RawMessage) error {
	return map[ocpp21j.Action]func(json.RawMessage) error{
		ocpp21j.ActionAFRRSignal:                  check[afrrsignal.Response],
		ocpp21j.ActionAdjustPeriodicEventStream:   check[adjustperiodiceventstream.Response],
		ocpp21j.ActionChangeTransactionTariff:     check[changetransactiontariff.Response],
		ocpp21j.ActionClearChargingProfile:        check[clearchargingprofile.Response],
		ocpp21j.ActionClearDERControl:             check[cleardercontrol.Response],
		ocpp21j.ActionClearTariffs:                check[cleartariffs.Response],
		ocpp21j.ActionGetChargingProfiles:         check[getchargingprofiles.Response],
		ocpp21j.ActionGetCompositeSchedule:        check[getcompositeschedule.Response],
		ocpp21j.ActionGetDERControl:               check[getdercontrol.Response],
		ocpp21j.ActionGetPeriodicEventStream:      check[getperiodiceventstream.Response],
		ocpp21j.ActionGetTariffs:                  check[gettariffs.Response],
		ocpp21j.ActionNotifyAllowedEnergyTransfer: check[notifyallowedenergytransfer.Response],
		ocpp21j.ActionRequestBatterySwap:          check[requestbatteryswap.Response],
		ocpp21j.ActionSetChargingProfile:          check[setchargingprofile.Response],
		ocpp21j.ActionSetDERControl:               check[setdercontrol.Response],
		ocpp21j.ActionSetDefaultTariff:            check[setdefaulttariff.Response],
		ocpp21j.ActionNotifyWebPaymentStarted:     check[notifywebpaymentstarted.Response],
		ocpp21j.ActionPublishFirmware:             check[publishfirmware.Response],
		ocpp21j.ActionUnpublishFirmware:           check[unpublishfirmware.Response],
		ocpp21j.ActionUpdateDynamicSchedule:       check[updatedynamicschedule.Response],
		ocpp21j.ActionUsePriorityCharging:         check[useprioritycharging.Response],
		ocpp21j.ActionCancelReservation:           check[cancelreservation.Response],
		ocpp21j.ActionCertificateSigned:           check[certificatesigned.Response],
		ocpp21j.ActionChangeAvailability:          check[changeavailability.Response],
		ocpp21j.ActionClearCache:                  check[clearcache.Response],
		ocpp21j.ActionClearDisplayMessage:         check[cleardisplaymessage.Response],
		ocpp21j.ActionClearVariableMonitoring:     check[clearvariablemonitoring.Response],
		ocpp21j.ActionCostUpdated:                 check[costupdated.Response],
		ocpp21j.ActionCustomerInformation:         check[customerinformation.Response],
		ocpp21j.ActionDataTransfer:                check[datatransfer.Response],
		ocpp21j.ActionDeleteCertificate:           check[deletecertificate.Response],
		ocpp21j.ActionGetBaseReport:               check[getbasereport.Response],
		ocpp21j.ActionGetDisplayMessages:          check[getdisplaymessages.Response],
		ocpp21j.ActionGetInstalledCertificateIds:  check[getinstalledcertificateids.Response],
		ocpp21j.ActionGetLocalListVersion:         check[getlocallistversion.Response],
		ocpp21j.ActionGetLog:                      check[getlog.Response],
		ocpp21j.ActionGetMonitoringReport:         check[getmonitoringreport.Response],
		ocpp21j.ActionGetReport:                   check[getreport.Response],
		ocpp21j.ActionGetTransactionStatus:        check[gettransactionstatus.Response],
		ocpp21j.ActionGetVariables:                check[getvariables.Response],
		ocpp21j.ActionInstallCertificate:          check[installcertificate.Response],
		ocpp21j.ActionRequestStartTransaction:     check[requeststarttransaction.Response],
		ocpp21j.ActionRequestStopTransaction:      check[requeststoptransaction.Response],
		ocpp21j.ActionReserveNow:                  check[reservenow.Response],
		ocpp21j.ActionReset:                       check[reset.Response],
		ocpp21j.ActionSendLocalList:               check[sendlocallist.Response],
		ocpp21j.ActionSetDisplayMessage:           check[setdisplaymessage.Response],
		ocpp21j.ActionSetMonitoringBase:           check[setmonitoringbase.Response],
		ocpp21j.ActionSetMonitoringLevel:          check[setmonitoringlevel.Response],
		ocpp21j.ActionSetNetworkProfile:           check[setnetworkprofile.Response],
		ocpp21j.ActionSetVariableMonitoring:       check[setvariablemonitoring.Response],
		ocpp21j.ActionSetVariables:                check[setvariables.Response],
		ocpp21j.ActionTriggerMessage:              check[triggermessage.Response],
		ocpp21j.ActionUnlockConnector:             check[unlockconnector.Response],
		ocpp21j.ActionUpdateFirmware:              check[updatefirmware.Response],
	}
}

// check returns the faults of the Payload of a response R.
func check[R ocpp21j.ResponsePayload](payload json.RawMessage) error {
	_, err := ocpp21j.DecodeResponse[R](payload)
	if err != nil {
		return err
	}

	return nil
}

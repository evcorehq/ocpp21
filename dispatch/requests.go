package dispatch

import (
	"github.com/evcorehq/ocpp21j"
	"github.com/evcorehq/ocpp21messages/afrrsignal"
	"github.com/evcorehq/ocpp21messages/cancelreservation"
	"github.com/evcorehq/ocpp21messages/certificatesigned"
	"github.com/evcorehq/ocpp21messages/changeavailability"
	"github.com/evcorehq/ocpp21messages/changetransactiontariff"
	"github.com/evcorehq/ocpp21messages/clearcache"
	"github.com/evcorehq/ocpp21messages/cleardercontrol"
	"github.com/evcorehq/ocpp21messages/cleardisplaymessage"
	"github.com/evcorehq/ocpp21messages/cleartariffs"
	"github.com/evcorehq/ocpp21messages/clearvariablemonitoring"
	"github.com/evcorehq/ocpp21messages/costupdated"
	"github.com/evcorehq/ocpp21messages/datatransfer"
	"github.com/evcorehq/ocpp21messages/deletecertificate"
	"github.com/evcorehq/ocpp21messages/getbasereport"
	"github.com/evcorehq/ocpp21messages/getcompositeschedule"
	"github.com/evcorehq/ocpp21messages/getdercontrol"
	"github.com/evcorehq/ocpp21messages/getdisplaymessages"
	"github.com/evcorehq/ocpp21messages/getinstalledcertificateids"
	"github.com/evcorehq/ocpp21messages/getlocallistversion"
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
	"github.com/evcorehq/ocpp21messages/requeststoptransaction"
	"github.com/evcorehq/ocpp21messages/reservenow"
	"github.com/evcorehq/ocpp21messages/reset"
	"github.com/evcorehq/ocpp21messages/setdefaulttariff"
	"github.com/evcorehq/ocpp21messages/setdisplaymessage"
	"github.com/evcorehq/ocpp21messages/setmonitoringbase"
	"github.com/evcorehq/ocpp21messages/setmonitoringlevel"
	"github.com/evcorehq/ocpp21messages/setnetworkprofile"
	"github.com/evcorehq/ocpp21messages/unlockconnector"
	"github.com/evcorehq/ocpp21messages/unpublishfirmware"
	"github.com/evcorehq/ocpp21messages/updatefirmware"
	"github.com/evcorehq/ocpp21messages/useprioritycharging"
)

// plainChecks returns the check of each Action of the CSMS that has no rule
// beyond the fields of its request.
func plainChecks() map[ocpp21j.Action]callCheck {
	return map[ocpp21j.Action]callCheck{
		ocpp21j.ActionAFRRSignal:                  obeys[afrrsignal.Request](),
		ocpp21j.ActionCancelReservation:           obeys[cancelreservation.Request](),
		ocpp21j.ActionCertificateSigned:           obeys[certificatesigned.Request](),
		ocpp21j.ActionChangeAvailability:          obeys[changeavailability.Request](),
		ocpp21j.ActionChangeTransactionTariff:     obeys[changetransactiontariff.Request](),
		ocpp21j.ActionClearCache:                  obeys[clearcache.Request](),
		ocpp21j.ActionClearDERControl:             obeys[cleardercontrol.Request](),
		ocpp21j.ActionClearDisplayMessage:         obeys[cleardisplaymessage.Request](),
		ocpp21j.ActionClearTariffs:                obeys[cleartariffs.Request](),
		ocpp21j.ActionClearVariableMonitoring:     obeys[clearvariablemonitoring.Request](),
		ocpp21j.ActionCostUpdated:                 obeys[costupdated.Request](),
		ocpp21j.ActionDataTransfer:                obeys[datatransfer.Request](),
		ocpp21j.ActionDeleteCertificate:           obeys[deletecertificate.Request](),
		ocpp21j.ActionGetBaseReport:               obeys[getbasereport.Request](),
		ocpp21j.ActionGetCompositeSchedule:        obeys[getcompositeschedule.Request](),
		ocpp21j.ActionGetDERControl:               obeys[getdercontrol.Request](),
		ocpp21j.ActionGetDisplayMessages:          obeys[getdisplaymessages.Request](),
		ocpp21j.ActionGetInstalledCertificateIds:  obeys[getinstalledcertificateids.Request](),
		ocpp21j.ActionGetLocalListVersion:         obeys[getlocallistversion.Request](),
		ocpp21j.ActionGetMonitoringReport:         obeys[getmonitoringreport.Request](),
		ocpp21j.ActionGetPeriodicEventStream:      obeys[getperiodiceventstream.Request](),
		ocpp21j.ActionGetReport:                   obeys[getreport.Request](),
		ocpp21j.ActionGetTariffs:                  obeys[gettariffs.Request](),
		ocpp21j.ActionGetTransactionStatus:        obeys[gettransactionstatus.Request](),
		ocpp21j.ActionGetVariables:                obeys[getvariables.Request](),
		ocpp21j.ActionInstallCertificate:          obeys[installcertificate.Request](),
		ocpp21j.ActionNotifyAllowedEnergyTransfer: obeys[notifyallowedenergytransfer.Request](),
		ocpp21j.ActionNotifyWebPaymentStarted:     obeys[notifywebpaymentstarted.Request](),
		ocpp21j.ActionPublishFirmware:             obeys[publishfirmware.Request](),
		ocpp21j.ActionRequestBatterySwap:          obeys[requestbatteryswap.Request](),
		ocpp21j.ActionRequestStopTransaction:      obeys[requeststoptransaction.Request](),
		ocpp21j.ActionReserveNow:                  obeys[reservenow.Request](),
		ocpp21j.ActionReset:                       obeys[reset.Request](),
		ocpp21j.ActionSetDefaultTariff:            obeys[setdefaulttariff.Request](),
		ocpp21j.ActionSetDisplayMessage:           obeys[setdisplaymessage.Request](),
		ocpp21j.ActionSetMonitoringBase:           obeys[setmonitoringbase.Request](),
		ocpp21j.ActionSetMonitoringLevel:          obeys[setmonitoringlevel.Request](),
		ocpp21j.ActionSetNetworkProfile:           obeys[setnetworkprofile.Request](),
		ocpp21j.ActionUnlockConnector:             obeys[unlockconnector.Request](),
		ocpp21j.ActionUnpublishFirmware:           obeys[unpublishfirmware.Request](),
		ocpp21j.ActionUpdateFirmware:              obeys[updatefirmware.Request](),
		ocpp21j.ActionUsePriorityCharging:         obeys[useprioritycharging.Request](),
	}
}

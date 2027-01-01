//go:build !functional && !integration

package dispatch_test

import (
	"encoding/json"
	"errors"
	"testing"

	"github.com/evcorehq/ocpp21/dispatch"
	"github.com/evcorehq/ocpp21/internal/testutil"
	"github.com/evcorehq/ocpp21j"
)

// commands returns every message that the CSMS sends.
func commands() []ocpp21j.Action {
	return []ocpp21j.Action{
		ocpp21j.ActionAFRRSignal,
		ocpp21j.ActionAdjustPeriodicEventStream,
		ocpp21j.ActionCancelReservation,
		ocpp21j.ActionCertificateSigned,
		ocpp21j.ActionChangeAvailability,
		ocpp21j.ActionChangeTransactionTariff,
		ocpp21j.ActionClearCache,
		ocpp21j.ActionClearChargingProfile,
		ocpp21j.ActionClearDERControl,
		ocpp21j.ActionClearDisplayMessage,
		ocpp21j.ActionClearTariffs,
		ocpp21j.ActionClearVariableMonitoring,
		ocpp21j.ActionCostUpdated,
		ocpp21j.ActionCustomerInformation,
		ocpp21j.ActionDataTransfer,
		ocpp21j.ActionDeleteCertificate,
		ocpp21j.ActionGetBaseReport,
		ocpp21j.ActionGetChargingProfiles,
		ocpp21j.ActionGetCompositeSchedule,
		ocpp21j.ActionGetDERControl,
		ocpp21j.ActionGetDisplayMessages,
		ocpp21j.ActionGetInstalledCertificateIds,
		ocpp21j.ActionGetLocalListVersion,
		ocpp21j.ActionGetLog,
		ocpp21j.ActionGetMonitoringReport,
		ocpp21j.ActionGetPeriodicEventStream,
		ocpp21j.ActionGetReport,
		ocpp21j.ActionGetTariffs,
		ocpp21j.ActionGetTransactionStatus,
		ocpp21j.ActionGetVariables,
		ocpp21j.ActionInstallCertificate,
		ocpp21j.ActionNotifyAllowedEnergyTransfer,
		ocpp21j.ActionNotifyWebPaymentStarted,
		ocpp21j.ActionPublishFirmware,
		ocpp21j.ActionRequestBatterySwap,
		ocpp21j.ActionRequestStartTransaction,
		ocpp21j.ActionRequestStopTransaction,
		ocpp21j.ActionReserveNow,
		ocpp21j.ActionReset,
		ocpp21j.ActionSendLocalList,
		ocpp21j.ActionSetChargingProfile,
		ocpp21j.ActionSetDERControl,
		ocpp21j.ActionSetDefaultTariff,
		ocpp21j.ActionSetDisplayMessage,
		ocpp21j.ActionSetMonitoringBase,
		ocpp21j.ActionSetMonitoringLevel,
		ocpp21j.ActionSetNetworkProfile,
		ocpp21j.ActionSetVariableMonitoring,
		ocpp21j.ActionSetVariables,
		ocpp21j.ActionTriggerMessage,
		ocpp21j.ActionUnlockConnector,
		ocpp21j.ActionUnpublishFirmware,
		ocpp21j.ActionUpdateDynamicSchedule,
		ocpp21j.ActionUpdateFirmware,
		ocpp21j.ActionUsePriorityCharging,
	}
}

// Part 2, Generic Requirements, FR.06: each response of the Charging Station
// is checked against the spec.
func TestCheckResponse_sample(t *testing.T) {
	t.Parallel()

	action := ocpp21j.ActionGetInstalledCertificateIds
	sample := testutil.Payload(t, "..", action.String()+"Response")

	testutil.NoError(t, dispatch.CheckResponse(action, sample.Full))
	testutil.NoError(t, dispatch.CheckResponse(action, sample.Minimal))
}

func TestCheckResponse_unknownField(t *testing.T) {
	t.Parallel()

	for _, action := range commands() {
		err := dispatch.CheckResponse(
			action, json.RawMessage(`{"unknownField":1}`),
		)

		_, ok := errors.AsType[*ocpp21j.PayloadError](err)
		if !ok {
			t.Errorf("CheckResponse of %s: %v, want a PayloadError",
				action, err)
		}
	}
}

// The response to a signed CALL is checked as the one to its normal message
// (Part 4, section 7.2).
func TestCheckResponse_signed(t *testing.T) {
	t.Parallel()

	err := dispatch.CheckResponse("Reset-Signed", json.RawMessage(`{}`))

	_, ok := errors.AsType[*ocpp21j.PayloadError](err)
	if !ok {
		t.Errorf("CheckResponse: %v, want a PayloadError", err)
	}
}

// The CSMS does not send Heartbeat, so its response is not checked.
func TestCheckResponse_otherAction(t *testing.T) {
	t.Parallel()

	err := dispatch.CheckResponse(
		ocpp21j.ActionHeartbeat, json.RawMessage(`{"unknownField":1}`),
	)
	if err != nil {
		t.Errorf("CheckResponse: %v, want nil", err)
	}
}

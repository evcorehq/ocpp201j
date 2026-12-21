//go:build !functional && !integration

package ocpp201j_test

import (
	"testing"

	"github.com/evcorehq/ocpp201j"
)

// allActions returns the Actions of the 64 messages of OCPP 2.0.1.
//
//nolint:funlen // One line for each of the 64 messages of Part 2.
func allActions() []ocpp201j.Action {
	return []ocpp201j.Action{
		ocpp201j.ActionAuthorize,
		ocpp201j.ActionBootNotification,
		ocpp201j.ActionCancelReservation,
		ocpp201j.ActionCertificateSigned,
		ocpp201j.ActionChangeAvailability,
		ocpp201j.ActionClearCache,
		ocpp201j.ActionClearChargingProfile,
		ocpp201j.ActionClearDisplayMessage,
		ocpp201j.ActionClearedChargingLimit,
		ocpp201j.ActionClearVariableMonitoring,
		ocpp201j.ActionCostUpdated,
		ocpp201j.ActionCustomerInformation,
		ocpp201j.ActionDataTransfer,
		ocpp201j.ActionDeleteCertificate,
		ocpp201j.ActionFirmwareStatusNotification,
		ocpp201j.ActionGet15118EVCertificate,
		ocpp201j.ActionGetBaseReport,
		ocpp201j.ActionGetCertificateStatus,
		ocpp201j.ActionGetChargingProfiles,
		ocpp201j.ActionGetCompositeSchedule,
		ocpp201j.ActionGetDisplayMessages,
		ocpp201j.ActionGetInstalledCertificateIds,
		ocpp201j.ActionGetLocalListVersion,
		ocpp201j.ActionGetLog,
		ocpp201j.ActionGetMonitoringReport,
		ocpp201j.ActionGetReport,
		ocpp201j.ActionGetTransactionStatus,
		ocpp201j.ActionGetVariables,
		ocpp201j.ActionHeartbeat,
		ocpp201j.ActionInstallCertificate,
		ocpp201j.ActionLogStatusNotification,
		ocpp201j.ActionMeterValues,
		ocpp201j.ActionNotifyChargingLimit,
		ocpp201j.ActionNotifyCustomerInformation,
		ocpp201j.ActionNotifyDisplayMessages,
		ocpp201j.ActionNotifyEVChargingNeeds,
		ocpp201j.ActionNotifyEVChargingSchedule,
		ocpp201j.ActionNotifyEvent,
		ocpp201j.ActionNotifyMonitoringReport,
		ocpp201j.ActionNotifyReport,
		ocpp201j.ActionPublishFirmware,
		ocpp201j.ActionPublishFirmwareStatusNotification,
		ocpp201j.ActionReportChargingProfiles,
		ocpp201j.ActionRequestStartTransaction,
		ocpp201j.ActionRequestStopTransaction,
		ocpp201j.ActionReservationStatusUpdate,
		ocpp201j.ActionReserveNow,
		ocpp201j.ActionReset,
		ocpp201j.ActionSecurityEventNotification,
		ocpp201j.ActionSendLocalList,
		ocpp201j.ActionSetChargingProfile,
		ocpp201j.ActionSetDisplayMessage,
		ocpp201j.ActionSetMonitoringBase,
		ocpp201j.ActionSetMonitoringLevel,
		ocpp201j.ActionSetNetworkProfile,
		ocpp201j.ActionSetVariableMonitoring,
		ocpp201j.ActionSetVariables,
		ocpp201j.ActionSignCertificate,
		ocpp201j.ActionStatusNotification,
		ocpp201j.ActionTransactionEvent,
		ocpp201j.ActionTriggerMessage,
		ocpp201j.ActionUnlockConnector,
		ocpp201j.ActionUnpublishFirmware,
		ocpp201j.ActionUpdateFirmware,
	}
}

// actionCount is the number of messages in OCPP 2.0.1 (Part 2, chapter 1).
const actionCount = 64

func TestAction_count(t *testing.T) {
	t.Parallel()

	if len(allActions()) != actionCount {
		t.Fatalf(errFmtGotWant, len(allActions()), actionCount)
	}
}

func TestAction_IsValid_allActions(t *testing.T) {
	t.Parallel()

	for _, action := range allActions() {
		if !action.IsValid() {
			t.Errorf("%q: IsValid() = false", action)
		}
	}
}

func TestAction_IsValid_caseSensitive(t *testing.T) {
	t.Parallel()

	if ocpp201j.Action("heartbeat").IsValid() {
		t.Fatal(`"heartbeat" must not be valid: Actions are case-sensitive`)
	}
}

func TestAction_IsValid_withRequestSuffix(t *testing.T) {
	t.Parallel()

	if ocpp201j.Action("HeartbeatRequest").IsValid() {
		t.Fatal(`"HeartbeatRequest" must not be valid: no "Request" suffix`)
	}
}

func TestAction_IsValid_signed(t *testing.T) {
	t.Parallel()

	if ocpp201j.Action("Heartbeat-Signed").IsValid() {
		t.Fatal(`"Heartbeat-Signed" must not be valid: no signed messages`)
	}
}

func TestAction_IsValid_empty(t *testing.T) {
	t.Parallel()

	if ocpp201j.Action("").IsValid() {
		t.Fatal(`"" must not be valid`)
	}
}

func TestAction_String(t *testing.T) {
	t.Parallel()

	if got := ocpp201j.ActionHeartbeat.String(); got != "Heartbeat" {
		t.Fatalf(errFmtGotWantQ, got, "Heartbeat")
	}
}

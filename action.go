package ocpp201j

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = Action("")

// Action is the Action of a [Call]: "The name of the remote procedure or
// action. This field SHALL contain a case-sensitive string. The field SHALL
// contain the OCPP Message name without the "Request" suffix. For example:
// For a "BootNotificationRequest", this field shall be set to
// "BootNotification"." (Table 5).
//
// OCPP 2.0.1 has 64 messages (Part 2, chapter 1, Messages), each a Request
// and a Response. The constants below hold their Actions. IsValid reports
// whether a value is one of them.
//
// [Parse] keeps the Action of a Call as received, also when it is not one of
// the 64. Section 4.1.7 makes a known Action a condition of a valid message,
// and Table 8 names the [CallError] for an unknown one:
// [ErrorCodeNotImplemented] ("Requested Action is not known by receiver").
// The application decides whether to send it. Use IsValid to find out.
//
// A signed message of section 7 has the Action with "-Signed" appended,
// such as "BootNotification-Signed". IsValid reports false for it, and
// IsSigned reports true: pass the Call to [ExtractSigned].
//
// Spec: OCPP 2.0.1 Part 4, sections 4.1.6 and 4.2.1, Table 5.
type Action string

// [Action] values: the messages of OCPP 2.0.1 Part 2, chapter 1, Messages,
// in the order of the spec.
const (
	// ActionAuthorize is "Authorize": AuthorizeRequest and
	// AuthorizeResponse (Part 2, Messages, section 1.1).
	ActionAuthorize Action = "Authorize"
	// ActionBootNotification is "BootNotification": BootNotificationRequest
	// and BootNotificationResponse (Part 2, Messages, section 1.2).
	ActionBootNotification Action = "BootNotification"
	// ActionCancelReservation is "CancelReservation":
	// CancelReservationRequest and CancelReservationResponse (Part 2,
	// Messages, section 1.3).
	ActionCancelReservation Action = "CancelReservation"
	// ActionCertificateSigned is "CertificateSigned":
	// CertificateSignedRequest and CertificateSignedResponse (Part 2,
	// Messages, section 1.4).
	ActionCertificateSigned Action = "CertificateSigned"
	// ActionChangeAvailability is "ChangeAvailability":
	// ChangeAvailabilityRequest and ChangeAvailabilityResponse (Part 2,
	// Messages, section 1.5).
	ActionChangeAvailability Action = "ChangeAvailability"
	// ActionClearCache is "ClearCache": ClearCacheRequest and
	// ClearCacheResponse (Part 2, Messages, section 1.6).
	ActionClearCache Action = "ClearCache"
	// ActionClearChargingProfile is "ClearChargingProfile":
	// ClearChargingProfileRequest and ClearChargingProfileResponse (Part 2,
	// Messages, section 1.7).
	ActionClearChargingProfile Action = "ClearChargingProfile"
	// ActionClearDisplayMessage is "ClearDisplayMessage":
	// ClearDisplayMessageRequest and ClearDisplayMessageResponse (Part 2,
	// Messages, section 1.8).
	ActionClearDisplayMessage Action = "ClearDisplayMessage"
	// ActionClearedChargingLimit is "ClearedChargingLimit":
	// ClearedChargingLimitRequest and ClearedChargingLimitResponse (Part 2,
	// Messages, section 1.9).
	ActionClearedChargingLimit Action = "ClearedChargingLimit"
	// ActionClearVariableMonitoring is "ClearVariableMonitoring":
	// ClearVariableMonitoringRequest and ClearVariableMonitoringResponse
	// (Part 2, Messages, section 1.10).
	ActionClearVariableMonitoring Action = "ClearVariableMonitoring"
	// ActionCostUpdated is "CostUpdated": CostUpdatedRequest and
	// CostUpdatedResponse (Part 2, Messages, section 1.11).
	ActionCostUpdated Action = "CostUpdated"
	// ActionCustomerInformation is "CustomerInformation":
	// CustomerInformationRequest and CustomerInformationResponse (Part 2,
	// Messages, section 1.12).
	ActionCustomerInformation Action = "CustomerInformation"
	// ActionDataTransfer is "DataTransfer": DataTransferRequest and
	// DataTransferResponse (Part 2, Messages, section 1.13).
	ActionDataTransfer Action = "DataTransfer"
	// ActionDeleteCertificate is "DeleteCertificate":
	// DeleteCertificateRequest and DeleteCertificateResponse (Part 2,
	// Messages, section 1.14).
	ActionDeleteCertificate Action = "DeleteCertificate"
	// ActionFirmwareStatusNotification is "FirmwareStatusNotification":
	// FirmwareStatusNotificationRequest and
	// FirmwareStatusNotificationResponse (Part 2, Messages, section 1.15).
	ActionFirmwareStatusNotification Action = "FirmwareStatusNotification"
	// ActionGet15118EVCertificate is "Get15118EVCertificate":
	// Get15118EVCertificateRequest and Get15118EVCertificateResponse (Part
	// 2, Messages, section 1.16).
	ActionGet15118EVCertificate Action = "Get15118EVCertificate"
	// ActionGetBaseReport is "GetBaseReport": GetBaseReportRequest and
	// GetBaseReportResponse (Part 2, Messages, section 1.17).
	ActionGetBaseReport Action = "GetBaseReport"
	// ActionGetCertificateStatus is "GetCertificateStatus":
	// GetCertificateStatusRequest and GetCertificateStatusResponse (Part 2,
	// Messages, section 1.18).
	ActionGetCertificateStatus Action = "GetCertificateStatus"
	// ActionGetChargingProfiles is "GetChargingProfiles":
	// GetChargingProfilesRequest and GetChargingProfilesResponse (Part 2,
	// Messages, section 1.19).
	ActionGetChargingProfiles Action = "GetChargingProfiles"
	// ActionGetCompositeSchedule is "GetCompositeSchedule":
	// GetCompositeScheduleRequest and GetCompositeScheduleResponse (Part 2,
	// Messages, section 1.20).
	ActionGetCompositeSchedule Action = "GetCompositeSchedule"
	// ActionGetDisplayMessages is "GetDisplayMessages":
	// GetDisplayMessagesRequest and GetDisplayMessagesResponse (Part 2,
	// Messages, section 1.21).
	ActionGetDisplayMessages Action = "GetDisplayMessages"
	// ActionGetInstalledCertificateIds is "GetInstalledCertificateIds":
	// GetInstalledCertificateIdsRequest and
	// GetInstalledCertificateIdsResponse (Part 2, Messages, section 1.22).
	ActionGetInstalledCertificateIds Action = "GetInstalledCertificateIds"
	// ActionGetLocalListVersion is "GetLocalListVersion":
	// GetLocalListVersionRequest and GetLocalListVersionResponse (Part 2,
	// Messages, section 1.23).
	ActionGetLocalListVersion Action = "GetLocalListVersion"
	// ActionGetLog is "GetLog": GetLogRequest and GetLogResponse (Part 2,
	// Messages, section 1.24).
	ActionGetLog Action = "GetLog"
	// ActionGetMonitoringReport is "GetMonitoringReport":
	// GetMonitoringReportRequest and GetMonitoringReportResponse (Part 2,
	// Messages, section 1.25).
	ActionGetMonitoringReport Action = "GetMonitoringReport"
	// ActionGetReport is "GetReport": GetReportRequest and
	// GetReportResponse (Part 2, Messages, section 1.26).
	ActionGetReport Action = "GetReport"
	// ActionGetTransactionStatus is "GetTransactionStatus":
	// GetTransactionStatusRequest and GetTransactionStatusResponse (Part 2,
	// Messages, section 1.27).
	ActionGetTransactionStatus Action = "GetTransactionStatus"
	// ActionGetVariables is "GetVariables": GetVariablesRequest and
	// GetVariablesResponse (Part 2, Messages, section 1.28).
	ActionGetVariables Action = "GetVariables"
	// ActionHeartbeat is "Heartbeat": HeartbeatRequest and
	// HeartbeatResponse (Part 2, Messages, section 1.29).
	ActionHeartbeat Action = "Heartbeat"
	// ActionInstallCertificate is "InstallCertificate":
	// InstallCertificateRequest and InstallCertificateResponse (Part 2,
	// Messages, section 1.30).
	ActionInstallCertificate Action = "InstallCertificate"
	// ActionLogStatusNotification is "LogStatusNotification":
	// LogStatusNotificationRequest and LogStatusNotificationResponse (Part
	// 2, Messages, section 1.31).
	ActionLogStatusNotification Action = "LogStatusNotification"
	// ActionMeterValues is "MeterValues": MeterValuesRequest and
	// MeterValuesResponse (Part 2, Messages, section 1.32).
	ActionMeterValues Action = "MeterValues"
	// ActionNotifyChargingLimit is "NotifyChargingLimit":
	// NotifyChargingLimitRequest and NotifyChargingLimitResponse (Part 2,
	// Messages, section 1.33).
	ActionNotifyChargingLimit Action = "NotifyChargingLimit"
	// ActionNotifyCustomerInformation is "NotifyCustomerInformation":
	// NotifyCustomerInformationRequest and
	// NotifyCustomerInformationResponse (Part 2, Messages, section 1.34).
	ActionNotifyCustomerInformation Action = "NotifyCustomerInformation"
	// ActionNotifyDisplayMessages is "NotifyDisplayMessages":
	// NotifyDisplayMessagesRequest and NotifyDisplayMessagesResponse (Part
	// 2, Messages, section 1.35).
	ActionNotifyDisplayMessages Action = "NotifyDisplayMessages"
	// ActionNotifyEVChargingNeeds is "NotifyEVChargingNeeds":
	// NotifyEVChargingNeedsRequest and NotifyEVChargingNeedsResponse (Part
	// 2, Messages, section 1.36).
	ActionNotifyEVChargingNeeds Action = "NotifyEVChargingNeeds"
	// ActionNotifyEVChargingSchedule is "NotifyEVChargingSchedule":
	// NotifyEVChargingScheduleRequest and NotifyEVChargingScheduleResponse
	// (Part 2, Messages, section 1.37).
	ActionNotifyEVChargingSchedule Action = "NotifyEVChargingSchedule"
	// ActionNotifyEvent is "NotifyEvent": NotifyEventRequest and
	// NotifyEventResponse (Part 2, Messages, section 1.38).
	ActionNotifyEvent Action = "NotifyEvent"
	// ActionNotifyMonitoringReport is "NotifyMonitoringReport":
	// NotifyMonitoringReportRequest and NotifyMonitoringReportResponse
	// (Part 2, Messages, section 1.39).
	ActionNotifyMonitoringReport Action = "NotifyMonitoringReport"
	// ActionNotifyReport is "NotifyReport": NotifyReportRequest and
	// NotifyReportResponse (Part 2, Messages, section 1.40).
	ActionNotifyReport Action = "NotifyReport"
	// ActionPublishFirmware is "PublishFirmware": PublishFirmwareRequest
	// and PublishFirmwareResponse (Part 2, Messages, section 1.41).
	ActionPublishFirmware Action = "PublishFirmware"
	// ActionPublishFirmwareStatusNotification is
	// "PublishFirmwareStatusNotification":
	// PublishFirmwareStatusNotificationRequest and
	// PublishFirmwareStatusNotificationResponse (Part 2, Messages, section
	// 1.42).
	ActionPublishFirmwareStatusNotification Action = "PublishFirmwareStatusNotification"
	// ActionReportChargingProfiles is "ReportChargingProfiles":
	// ReportChargingProfilesRequest and ReportChargingProfilesResponse
	// (Part 2, Messages, section 1.43).
	ActionReportChargingProfiles Action = "ReportChargingProfiles"
	// ActionRequestStartTransaction is "RequestStartTransaction":
	// RequestStartTransactionRequest and RequestStartTransactionResponse
	// (Part 2, Messages, section 1.44).
	ActionRequestStartTransaction Action = "RequestStartTransaction"
	// ActionRequestStopTransaction is "RequestStopTransaction":
	// RequestStopTransactionRequest and RequestStopTransactionResponse
	// (Part 2, Messages, section 1.45).
	ActionRequestStopTransaction Action = "RequestStopTransaction"
	// ActionReservationStatusUpdate is "ReservationStatusUpdate":
	// ReservationStatusUpdateRequest and ReservationStatusUpdateResponse
	// (Part 2, Messages, section 1.46).
	ActionReservationStatusUpdate Action = "ReservationStatusUpdate"
	// ActionReserveNow is "ReserveNow": ReserveNowRequest and
	// ReserveNowResponse (Part 2, Messages, section 1.47).
	ActionReserveNow Action = "ReserveNow"
	// ActionReset is "Reset": ResetRequest and ResetResponse (Part 2,
	// Messages, section 1.48).
	ActionReset Action = "Reset"
	// ActionSecurityEventNotification is "SecurityEventNotification":
	// SecurityEventNotificationRequest and
	// SecurityEventNotificationResponse (Part 2, Messages, section 1.49).
	ActionSecurityEventNotification Action = "SecurityEventNotification"
	// ActionSendLocalList is "SendLocalList": SendLocalListRequest and
	// SendLocalListResponse (Part 2, Messages, section 1.50).
	ActionSendLocalList Action = "SendLocalList"
	// ActionSetChargingProfile is "SetChargingProfile":
	// SetChargingProfileRequest and SetChargingProfileResponse (Part 2,
	// Messages, section 1.51).
	ActionSetChargingProfile Action = "SetChargingProfile"
	// ActionSetDisplayMessage is "SetDisplayMessage":
	// SetDisplayMessageRequest and SetDisplayMessageResponse (Part 2,
	// Messages, section 1.52).
	ActionSetDisplayMessage Action = "SetDisplayMessage"
	// ActionSetMonitoringBase is "SetMonitoringBase":
	// SetMonitoringBaseRequest and SetMonitoringBaseResponse (Part 2,
	// Messages, section 1.53).
	ActionSetMonitoringBase Action = "SetMonitoringBase"
	// ActionSetMonitoringLevel is "SetMonitoringLevel":
	// SetMonitoringLevelRequest and SetMonitoringLevelResponse (Part 2,
	// Messages, section 1.54).
	ActionSetMonitoringLevel Action = "SetMonitoringLevel"
	// ActionSetNetworkProfile is "SetNetworkProfile":
	// SetNetworkProfileRequest and SetNetworkProfileResponse (Part 2,
	// Messages, section 1.55).
	ActionSetNetworkProfile Action = "SetNetworkProfile"
	// ActionSetVariableMonitoring is "SetVariableMonitoring":
	// SetVariableMonitoringRequest and SetVariableMonitoringResponse (Part
	// 2, Messages, section 1.56).
	ActionSetVariableMonitoring Action = "SetVariableMonitoring"
	// ActionSetVariables is "SetVariables": SetVariablesRequest and
	// SetVariablesResponse (Part 2, Messages, section 1.57).
	ActionSetVariables Action = "SetVariables"
	// ActionSignCertificate is "SignCertificate": SignCertificateRequest
	// and SignCertificateResponse (Part 2, Messages, section 1.58).
	ActionSignCertificate Action = "SignCertificate"
	// ActionStatusNotification is "StatusNotification":
	// StatusNotificationRequest and StatusNotificationResponse (Part 2,
	// Messages, section 1.59).
	ActionStatusNotification Action = "StatusNotification"
	// ActionTransactionEvent is "TransactionEvent": TransactionEventRequest
	// and TransactionEventResponse (Part 2, Messages, section 1.60).
	ActionTransactionEvent Action = "TransactionEvent"
	// ActionTriggerMessage is "TriggerMessage": TriggerMessageRequest and
	// TriggerMessageResponse (Part 2, Messages, section 1.61).
	ActionTriggerMessage Action = "TriggerMessage"
	// ActionUnlockConnector is "UnlockConnector": UnlockConnectorRequest
	// and UnlockConnectorResponse (Part 2, Messages, section 1.62).
	ActionUnlockConnector Action = "UnlockConnector"
	// ActionUnpublishFirmware is "UnpublishFirmware":
	// UnpublishFirmwareRequest and UnpublishFirmwareResponse (Part 2,
	// Messages, section 1.63).
	ActionUnpublishFirmware Action = "UnpublishFirmware"
	// ActionUpdateFirmware is "UpdateFirmware": UpdateFirmwareRequest and
	// UpdateFirmwareResponse (Part 2, Messages, section 1.64).
	ActionUpdateFirmware Action = "UpdateFirmware"
)

// IsValid reports whether the value is the Action of one of the 64 messages
// of OCPP 2.0.1. The match is case-sensitive (Table 5).
//
//nolint:funlen // One case for each of the 64 messages of Part 2.
func (a Action) IsValid() bool {
	switch a {
	case ActionAuthorize,
		ActionBootNotification,
		ActionCancelReservation,
		ActionCertificateSigned,
		ActionChangeAvailability,
		ActionClearCache,
		ActionClearChargingProfile,
		ActionClearDisplayMessage,
		ActionClearedChargingLimit,
		ActionClearVariableMonitoring,
		ActionCostUpdated,
		ActionCustomerInformation,
		ActionDataTransfer,
		ActionDeleteCertificate,
		ActionFirmwareStatusNotification,
		ActionGet15118EVCertificate,
		ActionGetBaseReport,
		ActionGetCertificateStatus,
		ActionGetChargingProfiles,
		ActionGetCompositeSchedule,
		ActionGetDisplayMessages,
		ActionGetInstalledCertificateIds,
		ActionGetLocalListVersion,
		ActionGetLog,
		ActionGetMonitoringReport,
		ActionGetReport,
		ActionGetTransactionStatus,
		ActionGetVariables,
		ActionHeartbeat,
		ActionInstallCertificate,
		ActionLogStatusNotification,
		ActionMeterValues,
		ActionNotifyChargingLimit,
		ActionNotifyCustomerInformation,
		ActionNotifyDisplayMessages,
		ActionNotifyEVChargingNeeds,
		ActionNotifyEVChargingSchedule,
		ActionNotifyEvent,
		ActionNotifyMonitoringReport,
		ActionNotifyReport,
		ActionPublishFirmware,
		ActionPublishFirmwareStatusNotification,
		ActionReportChargingProfiles,
		ActionRequestStartTransaction,
		ActionRequestStopTransaction,
		ActionReservationStatusUpdate,
		ActionReserveNow,
		ActionReset,
		ActionSecurityEventNotification,
		ActionSendLocalList,
		ActionSetChargingProfile,
		ActionSetDisplayMessage,
		ActionSetMonitoringBase,
		ActionSetMonitoringLevel,
		ActionSetNetworkProfile,
		ActionSetVariableMonitoring,
		ActionSetVariables,
		ActionSignCertificate,
		ActionStatusNotification,
		ActionTransactionEvent,
		ActionTriggerMessage,
		ActionUnlockConnector,
		ActionUnpublishFirmware,
		ActionUpdateFirmware:
		return true
	default:
		return false
	}
}

// String returns the Action as written in the spec.
func (a Action) String() string {
	return string(a)
}

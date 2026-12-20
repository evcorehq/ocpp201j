package ocpp201j

import (
	"encoding/json"

	types "github.com/aasanchez/ocpp201types"
)

// readAPNType reads the fields of a APNType.
func readAPNType(obj *object) types.APNTypeFields {
	return types.APNTypeFields{
		Apn:         required(obj, "apn", string512()),
		ApnUserName: optional(obj, "apnUserName", string20()),
		ApnPassword: optional(obj, "apnPassword", string20()),
		SimPin:      optional(obj, "simPin", integer),
		PreferredNetwork: optional(
			obj,
			"preferredNetwork",
			identifierString6(),
		),
		UseOnlyPreferredNetwork: optional(
			obj,
			"useOnlyPreferredNetwork",
			boolean,
		),
		ApnAuthentication: required(
			obj,
			"apnAuthentication",
			fromText(
				"APNAuthenticationEnumType",
				types.ParseAPNAuthenticationEnumType,
			),
		),
		CustomData: optional(obj, "customData", customData),
	}
}

// apnTypeJSON is the JSON form of APNType (Datatypes 2.3).
type apnTypeJSON struct {
	Apn                     string         `json:"apn"`
	ApnUserName             *string        `json:"apnUserName,omitempty"`
	ApnPassword             *string        `json:"apnPassword,omitempty"`
	SimPin                  *int32         `json:"simPin,omitempty"`
	PreferredNetwork        *string        `json:"preferredNetwork,omitempty"`
	UseOnlyPreferredNetwork *bool          `json:"useOnlyPreferredNetwork,omitempty"`
	ApnAuthentication       string         `json:"apnAuthentication"`
	CustomData              customDataJSON `json:"customData,omitempty"`
}

// encodeAPNType returns the JSON form of value.
func encodeAPNType(value types.APNType) apnTypeJSON {
	return apnTypeJSON{
		Apn:                     text(value.Apn()),
		ApnUserName:             optionalText(value.ApnUserName()),
		ApnPassword:             optionalText(value.ApnPassword()),
		SimPin:                  optionalInteger(value.SimPin()),
		PreferredNetwork:        optionalText(value.PreferredNetwork()),
		UseOnlyPreferredNetwork: value.UseOnlyPreferredNetwork(),
		ApnAuthentication:       enum(value.ApnAuthentication()),
		CustomData:              optionalCustomData(value.CustomData()),
	}
}

// readCertificateHashDataType reads the fields of a CertificateHashDataType.
func readCertificateHashDataType(
	obj *object,
) types.CertificateHashDataTypeFields {
	return types.CertificateHashDataTypeFields{
		HashAlgorithm: required(
			obj,
			"hashAlgorithm",
			fromText("HashAlgorithmEnumType", types.ParseHashAlgorithmEnumType),
		),
		IssuerNameHash: required(obj, "issuerNameHash", identifierString128()),
		IssuerKeyHash:  required(obj, "issuerKeyHash", string128()),
		SerialNumber:   required(obj, "serialNumber", identifierString40()),
		CustomData:     optional(obj, "customData", customData),
	}
}

// certificateHashDataTypeJSON is the JSON form of CertificateHashDataType
// (Datatypes 2.6).
type certificateHashDataTypeJSON struct {
	HashAlgorithm  string         `json:"hashAlgorithm"`
	IssuerNameHash string         `json:"issuerNameHash"`
	IssuerKeyHash  string         `json:"issuerKeyHash"`
	SerialNumber   string         `json:"serialNumber"`
	CustomData     customDataJSON `json:"customData,omitempty"`
}

// encodeCertificateHashDataType returns the JSON form of value.
func encodeCertificateHashDataType(
	value types.CertificateHashDataType,
) certificateHashDataTypeJSON {
	return certificateHashDataTypeJSON{
		HashAlgorithm:  enum(value.HashAlgorithm()),
		IssuerNameHash: text(value.IssuerNameHash()),
		IssuerKeyHash:  text(value.IssuerKeyHash()),
		SerialNumber:   text(value.SerialNumber()),
		CustomData:     optionalCustomData(value.CustomData()),
	}
}

// readClearMonitoringResultType reads the fields of a
// ClearMonitoringResultType.
func readClearMonitoringResultType(
	obj *object,
) types.ClearMonitoringResultTypeFields {
	return types.ClearMonitoringResultTypeFields{
		Status: required(
			obj,
			"status",
			fromText(
				"ClearMonitoringStatusEnumType",
				types.ParseClearMonitoringStatusEnumType,
			),
		),
		Id: required(obj, "id", integer),
		StatusInfo: optional(
			obj,
			"statusInfo",
			class(
				"StatusInfoType",
				"Datatypes 2.47",
				readStatusInfoType,
				alwaysValid(types.NewStatusInfoType),
			),
		),
		CustomData: optional(obj, "customData", customData),
	}
}

// clearMonitoringResultTypeJSON is the JSON form of ClearMonitoringResultType
// (Datatypes 2.15).
type clearMonitoringResultTypeJSON struct {
	Status     string              `json:"status"`
	Id         int32               `json:"id"`
	StatusInfo *statusInfoTypeJSON `json:"statusInfo,omitempty"`
	CustomData customDataJSON      `json:"customData,omitempty"`
}

// encodeClearMonitoringResultType returns the JSON form of value.
func encodeClearMonitoringResultType(
	value types.ClearMonitoringResultType,
) clearMonitoringResultTypeJSON {
	return clearMonitoringResultTypeJSON{
		Status:     enum(value.Status()),
		Id:         integerNumber(value.Id()),
		StatusInfo: optionalClass(value.StatusInfo(), encodeStatusInfoType),
		CustomData: optionalCustomData(value.CustomData()),
	}
}

// readComponentType reads the fields of a ComponentType.
func readComponentType(obj *object) types.ComponentTypeFields {
	return types.ComponentTypeFields{
		Name:     required(obj, "name", identifierString50()),
		Instance: optional(obj, "instance", identifierString50()),
		Evse: optional(
			obj,
			"evse",
			class(
				"EVSEType",
				"Datatypes 2.23",
				readEVSEType,
				types.NewEVSEType,
			),
		),
		CustomData: optional(obj, "customData", customData),
	}
}

// componentTypeJSON is the JSON form of ComponentType (Datatypes 2.16).
type componentTypeJSON struct {
	Name       string         `json:"name"`
	Instance   *string        `json:"instance,omitempty"`
	Evse       *evseTypeJSON  `json:"evse,omitempty"`
	CustomData customDataJSON `json:"customData,omitempty"`
}

// encodeComponentType returns the JSON form of value.
func encodeComponentType(value types.ComponentType) componentTypeJSON {
	return componentTypeJSON{
		Name:       text(value.Name()),
		Instance:   optionalText(value.Instance()),
		Evse:       optionalClass(value.Evse(), encodeEVSEType),
		CustomData: optionalCustomData(value.CustomData()),
	}
}

// readComponentVariableType reads the fields of a ComponentVariableType.
func readComponentVariableType(obj *object) types.ComponentVariableTypeFields {
	return types.ComponentVariableTypeFields{
		Component: required(
			obj,
			"component",
			class(
				"ComponentType",
				"Datatypes 2.16",
				readComponentType,
				types.NewComponentType,
			),
		),
		Variable: optional(
			obj,
			"variable",
			class(
				"VariableType",
				"Datatypes 2.53",
				readVariableType,
				alwaysValid(types.NewVariableType),
			),
		),
		CustomData: optional(obj, "customData", customData),
	}
}

// componentVariableTypeJSON is the JSON form of ComponentVariableType
// (Datatypes 2.17).
type componentVariableTypeJSON struct {
	Component  componentTypeJSON `json:"component"`
	Variable   *variableTypeJSON `json:"variable,omitempty"`
	CustomData customDataJSON    `json:"customData,omitempty"`
}

// encodeComponentVariableType returns the JSON form of value.
func encodeComponentVariableType(
	value types.ComponentVariableType,
) componentVariableTypeJSON {
	return componentVariableTypeJSON{
		Component:  encodeComponentType(value.Component()),
		Variable:   optionalClass(value.Variable(), encodeVariableType),
		CustomData: optionalCustomData(value.CustomData()),
	}
}

// readEVSEType reads the fields of a EVSEType.
func readEVSEType(obj *object) types.EVSETypeFields {
	return types.EVSETypeFields{
		Id:          required(obj, "id", integer),
		ConnectorId: optional(obj, "connectorId", integer),
		CustomData:  optional(obj, "customData", customData),
	}
}

// evseTypeJSON is the JSON form of EVSEType (Datatypes 2.23).
type evseTypeJSON struct {
	Id          int32          `json:"id"`
	ConnectorId *int32         `json:"connectorId,omitempty"`
	CustomData  customDataJSON `json:"customData,omitempty"`
}

// encodeEVSEType returns the JSON form of value.
func encodeEVSEType(value types.EVSEType) evseTypeJSON {
	return evseTypeJSON{
		Id:          integerNumber(value.Id()),
		ConnectorId: optionalInteger(value.ConnectorId()),
		CustomData:  optionalCustomData(value.CustomData()),
	}
}

// readEventDataType reads the fields of a EventDataType.
func readEventDataType(obj *object) types.EventDataTypeFields {
	return types.EventDataTypeFields{
		EventId:   required(obj, "eventId", integer),
		Timestamp: required(obj, "timestamp", dateTime()),
		Trigger: required(
			obj,
			"trigger",
			fromText("EventTriggerEnumType", types.ParseEventTriggerEnumType),
		),
		Cause:       optional(obj, "cause", integer),
		ActualValue: required(obj, "actualValue", string2500()),
		TechCode:    optional(obj, "techCode", string50()),
		TechInfo:    optional(obj, "techInfo", string500()),
		Cleared:     optional(obj, "cleared", boolean),
		TransactionId: optional(
			obj,
			"transactionId",
			identifierString36(),
		),
		VariableMonitoringId: optional(obj, "variableMonitoringId", integer),
		EventNotificationType: required(
			obj,
			"eventNotificationType",
			fromText(
				"EventNotificationEnumType",
				types.ParseEventNotificationEnumType,
			),
		),
		Component: required(
			obj,
			"component",
			class(
				"ComponentType",
				"Datatypes 2.16",
				readComponentType,
				types.NewComponentType,
			),
		),
		Variable: required(
			obj,
			"variable",
			class(
				"VariableType",
				"Datatypes 2.53",
				readVariableType,
				alwaysValid(types.NewVariableType),
			),
		),
		CustomData: optional(obj, "customData", customData),
	}
}

// eventDataTypeJSON is the JSON form of EventDataType (Datatypes 2.22).
type eventDataTypeJSON struct {
	EventId               int32             `json:"eventId"`
	Timestamp             string            `json:"timestamp"`
	Trigger               string            `json:"trigger"`
	Cause                 *int32            `json:"cause,omitempty"`
	ActualValue           string            `json:"actualValue"`
	TechCode              *string           `json:"techCode,omitempty"`
	TechInfo              *string           `json:"techInfo,omitempty"`
	Cleared               *bool             `json:"cleared,omitempty"`
	TransactionId         *string           `json:"transactionId,omitempty"`
	VariableMonitoringId  *int32            `json:"variableMonitoringId,omitempty"`
	EventNotificationType string            `json:"eventNotificationType"`
	Component             componentTypeJSON `json:"component"`
	Variable              variableTypeJSON  `json:"variable"`
	CustomData            customDataJSON    `json:"customData,omitempty"`
}

// encodeEventDataType returns the JSON form of value.
func encodeEventDataType(value types.EventDataType) eventDataTypeJSON {
	return eventDataTypeJSON{
		EventId:               integerNumber(value.EventId()),
		Timestamp:             dateTimeText(value.Timestamp()),
		Trigger:               enum(value.Trigger()),
		Cause:                 optionalInteger(value.Cause()),
		ActualValue:           text(value.ActualValue()),
		TechCode:              optionalText(value.TechCode()),
		TechInfo:              optionalText(value.TechInfo()),
		Cleared:               value.Cleared(),
		TransactionId:         optionalText(value.TransactionId()),
		VariableMonitoringId:  optionalInteger(value.VariableMonitoringId()),
		EventNotificationType: enum(value.EventNotificationType()),
		Component:             encodeComponentType(value.Component()),
		Variable:              encodeVariableType(value.Variable()),
		CustomData:            optionalCustomData(value.CustomData()),
	}
}

// readGetVariableDataType reads the fields of a GetVariableDataType.
func readGetVariableDataType(obj *object) types.GetVariableDataTypeFields {
	return types.GetVariableDataTypeFields{
		AttributeType: optional(
			obj,
			"attributeType",
			fromText("AttributeEnumType", types.ParseAttributeEnumType),
		),
		Component: required(
			obj,
			"component",
			class(
				"ComponentType",
				"Datatypes 2.16",
				readComponentType,
				types.NewComponentType,
			),
		),
		Variable: required(
			obj,
			"variable",
			class(
				"VariableType",
				"Datatypes 2.53",
				readVariableType,
				alwaysValid(types.NewVariableType),
			),
		),
		CustomData: optional(obj, "customData", customData),
	}
}

// getVariableDataTypeJSON is the JSON form of GetVariableDataType (Datatypes
// 2.25).
type getVariableDataTypeJSON struct {
	AttributeType *string           `json:"attributeType,omitempty"`
	Component     componentTypeJSON `json:"component"`
	Variable      variableTypeJSON  `json:"variable"`
	CustomData    customDataJSON    `json:"customData,omitempty"`
}

// encodeGetVariableDataType returns the JSON form of value.
func encodeGetVariableDataType(
	value types.GetVariableDataType,
) getVariableDataTypeJSON {
	return getVariableDataTypeJSON{
		AttributeType: optionalEnum(value.AttributeType()),
		Component:     encodeComponentType(value.Component()),
		Variable:      encodeVariableType(value.Variable()),
		CustomData:    optionalCustomData(value.CustomData()),
	}
}

// readGetVariableResultType reads the fields of a GetVariableResultType.
func readGetVariableResultType(obj *object) types.GetVariableResultTypeFields {
	return types.GetVariableResultTypeFields{
		AttributeStatus: required(
			obj,
			"attributeStatus",
			fromText(
				"GetVariableStatusEnumType",
				types.ParseGetVariableStatusEnumType,
			),
		),
		AttributeType: optional(
			obj,
			"attributeType",
			fromText("AttributeEnumType", types.ParseAttributeEnumType),
		),
		AttributeValue: optional(obj, "attributeValue", string2500()),
		Component: required(
			obj,
			"component",
			class(
				"ComponentType",
				"Datatypes 2.16",
				readComponentType,
				types.NewComponentType,
			),
		),
		Variable: required(
			obj,
			"variable",
			class(
				"VariableType",
				"Datatypes 2.53",
				readVariableType,
				alwaysValid(types.NewVariableType),
			),
		),
		AttributeStatusInfo: optional(
			obj,
			"attributeStatusInfo",
			class(
				"StatusInfoType",
				"Datatypes 2.47",
				readStatusInfoType,
				alwaysValid(types.NewStatusInfoType),
			),
		),
		CustomData: optional(obj, "customData", customData),
	}
}

// getVariableResultTypeJSON is the JSON form of GetVariableResultType
// (Datatypes 2.26).
type getVariableResultTypeJSON struct {
	AttributeStatus     string              `json:"attributeStatus"`
	AttributeType       *string             `json:"attributeType,omitempty"`
	AttributeValue      *string             `json:"attributeValue,omitempty"`
	Component           componentTypeJSON   `json:"component"`
	Variable            variableTypeJSON    `json:"variable"`
	AttributeStatusInfo *statusInfoTypeJSON `json:"attributeStatusInfo,omitempty"`
	CustomData          customDataJSON      `json:"customData,omitempty"`
}

// encodeGetVariableResultType returns the JSON form of value.
func encodeGetVariableResultType(
	value types.GetVariableResultType,
) getVariableResultTypeJSON {
	return getVariableResultTypeJSON{
		AttributeStatus: enum(value.AttributeStatus()),
		AttributeType:   optionalEnum(value.AttributeType()),
		AttributeValue:  optionalText(value.AttributeValue()),
		Component:       encodeComponentType(value.Component()),
		Variable:        encodeVariableType(value.Variable()),
		AttributeStatusInfo: optionalClass(
			value.AttributeStatusInfo(),
			encodeStatusInfoType,
		),
		CustomData: optionalCustomData(value.CustomData()),
	}
}

// readLogParametersType reads the fields of a LogParametersType.
func readLogParametersType(obj *object) types.LogParametersTypeFields {
	return types.LogParametersTypeFields{
		RemoteLocation:  required(obj, "remoteLocation", string512()),
		OldestTimestamp: optional(obj, "oldestTimestamp", dateTime()),
		LatestTimestamp: optional(obj, "latestTimestamp", dateTime()),
		CustomData:      optional(obj, "customData", customData),
	}
}

// logParametersTypeJSON is the JSON form of LogParametersType (Datatypes 2.29).
type logParametersTypeJSON struct {
	RemoteLocation  string         `json:"remoteLocation"`
	OldestTimestamp *string        `json:"oldestTimestamp,omitempty"`
	LatestTimestamp *string        `json:"latestTimestamp,omitempty"`
	CustomData      customDataJSON `json:"customData,omitempty"`
}

// encodeLogParametersType returns the JSON form of value.
func encodeLogParametersType(
	value types.LogParametersType,
) logParametersTypeJSON {
	return logParametersTypeJSON{
		RemoteLocation:  text(value.RemoteLocation()),
		OldestTimestamp: optionalDateTime(value.OldestTimestamp()),
		LatestTimestamp: optionalDateTime(value.LatestTimestamp()),
		CustomData:      optionalCustomData(value.CustomData()),
	}
}

// readMonitoringDataType reads the fields of a MonitoringDataType.
func readMonitoringDataType(obj *object) types.MonitoringDataTypeFields {
	return types.MonitoringDataTypeFields{
		Component: required(
			obj,
			"component",
			class(
				"ComponentType",
				"Datatypes 2.16",
				readComponentType,
				types.NewComponentType,
			),
		),
		Variable: required(
			obj,
			"variable",
			class(
				"VariableType",
				"Datatypes 2.53",
				readVariableType,
				alwaysValid(types.NewVariableType),
			),
		),
		VariableMonitoring: required(
			obj,
			"variableMonitoring",
			list(
				"VariableMonitoringType",
				"1..*",
				class(
					"VariableMonitoringType",
					"Datatypes 2.52",
					readVariableMonitoringType,
					types.NewVariableMonitoringType,
				),
			),
		),
		CustomData: optional(obj, "customData", customData),
	}
}

// monitoringDataTypeJSON is the JSON form of MonitoringDataType (Datatypes
// 2.34).
type monitoringDataTypeJSON struct {
	Component          componentTypeJSON            `json:"component"`
	Variable           variableTypeJSON             `json:"variable"`
	VariableMonitoring []variableMonitoringTypeJSON `json:"variableMonitoring"`
	CustomData         customDataJSON               `json:"customData,omitempty"`
}

// encodeMonitoringDataType returns the JSON form of value.
func encodeMonitoringDataType(
	value types.MonitoringDataType,
) monitoringDataTypeJSON {
	return monitoringDataTypeJSON{
		Component: encodeComponentType(value.Component()),
		Variable:  encodeVariableType(value.Variable()),
		VariableMonitoring: listOf(
			value.VariableMonitoring(),
			encodeVariableMonitoringType,
		),
		CustomData: optionalCustomData(value.CustomData()),
	}
}

// readNetworkConnectionProfileType reads the fields of a
// NetworkConnectionProfileType.
func readNetworkConnectionProfileType(
	obj *object,
) types.NetworkConnectionProfileTypeFields {
	return types.NetworkConnectionProfileTypeFields{
		OcppVersion: required(
			obj,
			"ocppVersion",
			fromText("OCPPVersionEnumType", types.ParseOCPPVersionEnumType),
		),
		OcppTransport: required(
			obj,
			"ocppTransport",
			fromText("OCPPTransportEnumType", types.ParseOCPPTransportEnumType),
		),
		OcppCsmsUrl:     required(obj, "ocppCsmsUrl", string512()),
		MessageTimeout:  required(obj, "messageTimeout", integer),
		SecurityProfile: required(obj, "securityProfile", integer),
		OcppInterface: required(
			obj,
			"ocppInterface",
			fromText("OCPPInterfaceEnumType", types.ParseOCPPInterfaceEnumType),
		),
		Vpn: optional(
			obj,
			"vpn",
			class("VPNType", "Datatypes 2.54", readVPNType, types.NewVPNType),
		),
		Apn: optional(
			obj,
			"apn",
			class("APNType", "Datatypes 2.3", readAPNType, types.NewAPNType),
		),
		CustomData: optional(obj, "customData", customData),
	}
}

// networkConnectionProfileTypeJSON is the JSON form of
// NetworkConnectionProfileType (Datatypes 2.35).
type networkConnectionProfileTypeJSON struct {
	OcppVersion     string         `json:"ocppVersion"`
	OcppTransport   string         `json:"ocppTransport"`
	OcppCsmsUrl     string         `json:"ocppCsmsUrl"`
	MessageTimeout  int32          `json:"messageTimeout"`
	SecurityProfile int32          `json:"securityProfile"`
	OcppInterface   string         `json:"ocppInterface"`
	Vpn             *vpnTypeJSON   `json:"vpn,omitempty"`
	Apn             *apnTypeJSON   `json:"apn,omitempty"`
	CustomData      customDataJSON `json:"customData,omitempty"`
}

// encodeNetworkConnectionProfileType returns the JSON form of value.
func encodeNetworkConnectionProfileType(
	value types.NetworkConnectionProfileType,
) networkConnectionProfileTypeJSON {
	return networkConnectionProfileTypeJSON{
		OcppVersion:     enum(value.OcppVersion()),
		OcppTransport:   enum(value.OcppTransport()),
		OcppCsmsUrl:     text(value.OcppCsmsUrl()),
		MessageTimeout:  integerNumber(value.MessageTimeout()),
		SecurityProfile: integerNumber(value.SecurityProfile()),
		OcppInterface:   enum(value.OcppInterface()),
		Vpn:             optionalClass(value.Vpn(), encodeVPNType),
		Apn:             optionalClass(value.Apn(), encodeAPNType),
		CustomData:      optionalCustomData(value.CustomData()),
	}
}

// readReportDataType reads the fields of a ReportDataType.
func readReportDataType(obj *object) types.ReportDataTypeFields {
	return types.ReportDataTypeFields{
		Component: required(
			obj,
			"component",
			class(
				"ComponentType",
				"Datatypes 2.16",
				readComponentType,
				types.NewComponentType,
			),
		),
		Variable: required(
			obj,
			"variable",
			class(
				"VariableType",
				"Datatypes 2.53",
				readVariableType,
				alwaysValid(types.NewVariableType),
			),
		),
		VariableAttribute: required(
			obj,
			"variableAttribute",
			list(
				"VariableAttributeType",
				"1..4",
				class(
					"VariableAttributeType",
					"Datatypes 2.50",
					readVariableAttributeType,
					types.NewVariableAttributeType,
				),
			),
		),
		VariableCharacteristics: optional(
			obj,
			"variableCharacteristics",
			class(
				"VariableCharacteristicsType",
				"Datatypes 2.51",
				readVariableCharacteristicsType,
				types.NewVariableCharacteristicsType,
			),
		),
		CustomData: optional(obj, "customData", customData),
	}
}

// reportDataTypeJSON is the JSON form of ReportDataType (Datatypes 2.38).
type reportDataTypeJSON struct {
	Component               componentTypeJSON                `json:"component"`
	Variable                variableTypeJSON                 `json:"variable"`
	VariableAttribute       []variableAttributeTypeJSON      `json:"variableAttribute"`
	VariableCharacteristics *variableCharacteristicsTypeJSON `json:"variableCharacteristics,omitempty"`
	CustomData              customDataJSON                   `json:"customData,omitempty"`
}

// encodeReportDataType returns the JSON form of value.
func encodeReportDataType(value types.ReportDataType) reportDataTypeJSON {
	return reportDataTypeJSON{
		Component: encodeComponentType(value.Component()),
		Variable:  encodeVariableType(value.Variable()),
		VariableAttribute: listOf(
			value.VariableAttribute(),
			encodeVariableAttributeType,
		),
		VariableCharacteristics: optionalClass(
			value.VariableCharacteristics(),
			encodeVariableCharacteristicsType,
		),
		CustomData: optionalCustomData(value.CustomData()),
	}
}

// readSetMonitoringDataType reads the fields of a SetMonitoringDataType.
func readSetMonitoringDataType(obj *object) types.SetMonitoringDataTypeFields {
	return types.SetMonitoringDataTypeFields{
		Id:          optional(obj, "id", integer),
		Transaction: optional(obj, "transaction", boolean),
		Value:       required(obj, "value", decimal),
		Type: required(
			obj,
			"type",
			fromText("MonitorEnumType", types.ParseMonitorEnumType),
		),
		Severity: required(obj, "severity", integer),
		Component: required(
			obj,
			"component",
			class(
				"ComponentType",
				"Datatypes 2.16",
				readComponentType,
				types.NewComponentType,
			),
		),
		Variable: required(
			obj,
			"variable",
			class(
				"VariableType",
				"Datatypes 2.53",
				readVariableType,
				alwaysValid(types.NewVariableType),
			),
		),
		CustomData: optional(obj, "customData", customData),
	}
}

// setMonitoringDataTypeJSON is the JSON form of SetMonitoringDataType
// (Datatypes 2.42).
type setMonitoringDataTypeJSON struct {
	Id          *int32            `json:"id,omitempty"`
	Transaction *bool             `json:"transaction,omitempty"`
	Value       json.Number       `json:"value"`
	Type        string            `json:"type"`
	Severity    int32             `json:"severity"`
	Component   componentTypeJSON `json:"component"`
	Variable    variableTypeJSON  `json:"variable"`
	CustomData  customDataJSON    `json:"customData,omitempty"`
}

// encodeSetMonitoringDataType returns the JSON form of value.
func encodeSetMonitoringDataType(
	value types.SetMonitoringDataType,
) setMonitoringDataTypeJSON {
	return setMonitoringDataTypeJSON{
		Id:          optionalInteger(value.Id()),
		Transaction: value.Transaction(),
		Value:       decimalNumber(value.Value()),
		Type:        enum(value.Type()),
		Severity:    integerNumber(value.Severity()),
		Component:   encodeComponentType(value.Component()),
		Variable:    encodeVariableType(value.Variable()),
		CustomData:  optionalCustomData(value.CustomData()),
	}
}

// readSetMonitoringResultType reads the fields of a SetMonitoringResultType.
func readSetMonitoringResultType(
	obj *object,
) types.SetMonitoringResultTypeFields {
	return types.SetMonitoringResultTypeFields{
		Id: optional(obj, "id", integer),
		Status: required(
			obj,
			"status",
			fromText(
				"SetMonitoringStatusEnumType",
				types.ParseSetMonitoringStatusEnumType,
			),
		),
		Type: required(
			obj,
			"type",
			fromText("MonitorEnumType", types.ParseMonitorEnumType),
		),
		Severity: required(obj, "severity", integer),
		Component: required(
			obj,
			"component",
			class(
				"ComponentType",
				"Datatypes 2.16",
				readComponentType,
				types.NewComponentType,
			),
		),
		Variable: required(
			obj,
			"variable",
			class(
				"VariableType",
				"Datatypes 2.53",
				readVariableType,
				alwaysValid(types.NewVariableType),
			),
		),
		StatusInfo: optional(
			obj,
			"statusInfo",
			class(
				"StatusInfoType",
				"Datatypes 2.47",
				readStatusInfoType,
				alwaysValid(types.NewStatusInfoType),
			),
		),
		CustomData: optional(obj, "customData", customData),
	}
}

// setMonitoringResultTypeJSON is the JSON form of SetMonitoringResultType
// (Datatypes 2.43).
type setMonitoringResultTypeJSON struct {
	Id         *int32              `json:"id,omitempty"`
	Status     string              `json:"status"`
	Type       string              `json:"type"`
	Severity   int32               `json:"severity"`
	Component  componentTypeJSON   `json:"component"`
	Variable   variableTypeJSON    `json:"variable"`
	StatusInfo *statusInfoTypeJSON `json:"statusInfo,omitempty"`
	CustomData customDataJSON      `json:"customData,omitempty"`
}

// encodeSetMonitoringResultType returns the JSON form of value.
func encodeSetMonitoringResultType(
	value types.SetMonitoringResultType,
) setMonitoringResultTypeJSON {
	return setMonitoringResultTypeJSON{
		Id:         optionalInteger(value.Id()),
		Status:     enum(value.Status()),
		Type:       enum(value.Type()),
		Severity:   integerNumber(value.Severity()),
		Component:  encodeComponentType(value.Component()),
		Variable:   encodeVariableType(value.Variable()),
		StatusInfo: optionalClass(value.StatusInfo(), encodeStatusInfoType),
		CustomData: optionalCustomData(value.CustomData()),
	}
}

// readSetVariableDataType reads the fields of a SetVariableDataType.
func readSetVariableDataType(obj *object) types.SetVariableDataTypeFields {
	return types.SetVariableDataTypeFields{
		AttributeType: optional(
			obj,
			"attributeType",
			fromText("AttributeEnumType", types.ParseAttributeEnumType),
		),
		AttributeValue: required(obj, "attributeValue", string1000()),
		Component: required(
			obj,
			"component",
			class(
				"ComponentType",
				"Datatypes 2.16",
				readComponentType,
				types.NewComponentType,
			),
		),
		Variable: required(
			obj,
			"variable",
			class(
				"VariableType",
				"Datatypes 2.53",
				readVariableType,
				alwaysValid(types.NewVariableType),
			),
		),
		CustomData: optional(obj, "customData", customData),
	}
}

// setVariableDataTypeJSON is the JSON form of SetVariableDataType (Datatypes
// 2.44).
type setVariableDataTypeJSON struct {
	AttributeType  *string           `json:"attributeType,omitempty"`
	AttributeValue string            `json:"attributeValue"`
	Component      componentTypeJSON `json:"component"`
	Variable       variableTypeJSON  `json:"variable"`
	CustomData     customDataJSON    `json:"customData,omitempty"`
}

// encodeSetVariableDataType returns the JSON form of value.
func encodeSetVariableDataType(
	value types.SetVariableDataType,
) setVariableDataTypeJSON {
	return setVariableDataTypeJSON{
		AttributeType:  optionalEnum(value.AttributeType()),
		AttributeValue: text(value.AttributeValue()),
		Component:      encodeComponentType(value.Component()),
		Variable:       encodeVariableType(value.Variable()),
		CustomData:     optionalCustomData(value.CustomData()),
	}
}

// readSetVariableResultType reads the fields of a SetVariableResultType.
func readSetVariableResultType(obj *object) types.SetVariableResultTypeFields {
	return types.SetVariableResultTypeFields{
		AttributeType: optional(
			obj,
			"attributeType",
			fromText("AttributeEnumType", types.ParseAttributeEnumType),
		),
		AttributeStatus: required(
			obj,
			"attributeStatus",
			fromText(
				"SetVariableStatusEnumType",
				types.ParseSetVariableStatusEnumType,
			),
		),
		Component: required(
			obj,
			"component",
			class(
				"ComponentType",
				"Datatypes 2.16",
				readComponentType,
				types.NewComponentType,
			),
		),
		Variable: required(
			obj,
			"variable",
			class(
				"VariableType",
				"Datatypes 2.53",
				readVariableType,
				alwaysValid(types.NewVariableType),
			),
		),
		AttributeStatusInfo: optional(
			obj,
			"attributeStatusInfo",
			class(
				"StatusInfoType",
				"Datatypes 2.47",
				readStatusInfoType,
				alwaysValid(types.NewStatusInfoType),
			),
		),
		CustomData: optional(obj, "customData", customData),
	}
}

// setVariableResultTypeJSON is the JSON form of SetVariableResultType
// (Datatypes 2.45).
type setVariableResultTypeJSON struct {
	AttributeType       *string             `json:"attributeType,omitempty"`
	AttributeStatus     string              `json:"attributeStatus"`
	Component           componentTypeJSON   `json:"component"`
	Variable            variableTypeJSON    `json:"variable"`
	AttributeStatusInfo *statusInfoTypeJSON `json:"attributeStatusInfo,omitempty"`
	CustomData          customDataJSON      `json:"customData,omitempty"`
}

// encodeSetVariableResultType returns the JSON form of value.
func encodeSetVariableResultType(
	value types.SetVariableResultType,
) setVariableResultTypeJSON {
	return setVariableResultTypeJSON{
		AttributeType:   optionalEnum(value.AttributeType()),
		AttributeStatus: enum(value.AttributeStatus()),
		Component:       encodeComponentType(value.Component()),
		Variable:        encodeVariableType(value.Variable()),
		AttributeStatusInfo: optionalClass(
			value.AttributeStatusInfo(),
			encodeStatusInfoType,
		),
		CustomData: optionalCustomData(value.CustomData()),
	}
}

// readVPNType reads the fields of a VPNType.
func readVPNType(obj *object) types.VPNTypeFields {
	return types.VPNTypeFields{
		Server:   required(obj, "server", string512()),
		User:     required(obj, "user", string20()),
		Group:    optional(obj, "group", string20()),
		Password: required(obj, "password", string20()),
		Key:      required(obj, "key", string255()),
		Type: required(
			obj,
			"type",
			fromText("VPNEnumType", types.ParseVPNEnumType),
		),
		CustomData: optional(obj, "customData", customData),
	}
}

// vpnTypeJSON is the JSON form of VPNType (Datatypes 2.54).
type vpnTypeJSON struct {
	Server     string         `json:"server"`
	User       string         `json:"user"`
	Group      *string        `json:"group,omitempty"`
	Password   string         `json:"password"`
	Key        string         `json:"key"`
	Type       string         `json:"type"`
	CustomData customDataJSON `json:"customData,omitempty"`
}

// encodeVPNType returns the JSON form of value.
func encodeVPNType(value types.VPNType) vpnTypeJSON {
	return vpnTypeJSON{
		Server:     text(value.Server()),
		User:       text(value.User()),
		Group:      optionalText(value.Group()),
		Password:   text(value.Password()),
		Key:        text(value.Key()),
		Type:       enum(value.Type()),
		CustomData: optionalCustomData(value.CustomData()),
	}
}

// readVariableAttributeType reads the fields of a VariableAttributeType.
func readVariableAttributeType(obj *object) types.VariableAttributeTypeFields {
	return types.VariableAttributeTypeFields{
		Type: optional(
			obj,
			"type",
			fromText("AttributeEnumType", types.ParseAttributeEnumType),
		),
		Value: optional(obj, "value", string2500()),
		Mutability: optional(
			obj,
			"mutability",
			fromText("MutabilityEnumType", types.ParseMutabilityEnumType),
		),
		Persistent: optional(obj, "persistent", boolean),
		Constant:   optional(obj, "constant", boolean),
		CustomData: optional(obj, "customData", customData),
	}
}

// variableAttributeTypeJSON is the JSON form of VariableAttributeType
// (Datatypes 2.50).
type variableAttributeTypeJSON struct {
	Type       *string        `json:"type,omitempty"`
	Value      *string        `json:"value,omitempty"`
	Mutability *string        `json:"mutability,omitempty"`
	Persistent *bool          `json:"persistent,omitempty"`
	Constant   *bool          `json:"constant,omitempty"`
	CustomData customDataJSON `json:"customData,omitempty"`
}

// encodeVariableAttributeType returns the JSON form of value.
func encodeVariableAttributeType(
	value types.VariableAttributeType,
) variableAttributeTypeJSON {
	return variableAttributeTypeJSON{
		Type:       optionalEnum(value.Type()),
		Value:      optionalText(value.Value()),
		Mutability: optionalEnum(value.Mutability()),
		Persistent: value.Persistent(),
		Constant:   value.Constant(),
		CustomData: optionalCustomData(value.CustomData()),
	}
}

// readVariableCharacteristicsType reads the fields of a
// VariableCharacteristicsType.
func readVariableCharacteristicsType(
	obj *object,
) types.VariableCharacteristicsTypeFields {
	return types.VariableCharacteristicsTypeFields{
		Unit: optional(obj, "unit", string16()),
		DataType: required(
			obj,
			"dataType",
			fromText("DataEnumType", types.ParseDataEnumType),
		),
		MinLimit:           optional(obj, "minLimit", decimal),
		MaxLimit:           optional(obj, "maxLimit", decimal),
		ValuesList:         optional(obj, "valuesList", string1000()),
		SupportsMonitoring: required(obj, "supportsMonitoring", boolean),
		CustomData:         optional(obj, "customData", customData),
	}
}

// variableCharacteristicsTypeJSON is the JSON form of
// VariableCharacteristicsType (Datatypes 2.51).
type variableCharacteristicsTypeJSON struct {
	Unit               *string        `json:"unit,omitempty"`
	DataType           string         `json:"dataType"`
	MinLimit           *json.Number   `json:"minLimit,omitempty"`
	MaxLimit           *json.Number   `json:"maxLimit,omitempty"`
	ValuesList         *string        `json:"valuesList,omitempty"`
	SupportsMonitoring bool           `json:"supportsMonitoring"`
	CustomData         customDataJSON `json:"customData,omitempty"`
}

// encodeVariableCharacteristicsType returns the JSON form of value.
func encodeVariableCharacteristicsType(
	value types.VariableCharacteristicsType,
) variableCharacteristicsTypeJSON {
	return variableCharacteristicsTypeJSON{
		Unit:               optionalText(value.Unit()),
		DataType:           enum(value.DataType()),
		MinLimit:           optionalDecimal(value.MinLimit()),
		MaxLimit:           optionalDecimal(value.MaxLimit()),
		ValuesList:         optionalText(value.ValuesList()),
		SupportsMonitoring: value.SupportsMonitoring(),
		CustomData:         optionalCustomData(value.CustomData()),
	}
}

// readVariableMonitoringType reads the fields of a VariableMonitoringType.
func readVariableMonitoringType(
	obj *object,
) types.VariableMonitoringTypeFields {
	return types.VariableMonitoringTypeFields{
		Id:          required(obj, "id", integer),
		Transaction: required(obj, "transaction", boolean),
		Value:       required(obj, "value", decimal),
		Type: required(
			obj,
			"type",
			fromText("MonitorEnumType", types.ParseMonitorEnumType),
		),
		Severity:   required(obj, "severity", integer),
		CustomData: optional(obj, "customData", customData),
	}
}

// variableMonitoringTypeJSON is the JSON form of VariableMonitoringType
// (Datatypes 2.52).
type variableMonitoringTypeJSON struct {
	Id          int32          `json:"id"`
	Transaction bool           `json:"transaction"`
	Value       json.Number    `json:"value"`
	Type        string         `json:"type"`
	Severity    int32          `json:"severity"`
	CustomData  customDataJSON `json:"customData,omitempty"`
}

// encodeVariableMonitoringType returns the JSON form of value.
func encodeVariableMonitoringType(
	value types.VariableMonitoringType,
) variableMonitoringTypeJSON {
	return variableMonitoringTypeJSON{
		Id:          integerNumber(value.Id()),
		Transaction: value.Transaction(),
		Value:       decimalNumber(value.Value()),
		Type:        enum(value.Type()),
		Severity:    integerNumber(value.Severity()),
		CustomData:  optionalCustomData(value.CustomData()),
	}
}

// readVariableType reads the fields of a VariableType.
func readVariableType(obj *object) types.VariableTypeFields {
	return types.VariableTypeFields{
		Name:       required(obj, "name", identifierString50()),
		Instance:   optional(obj, "instance", identifierString50()),
		CustomData: optional(obj, "customData", customData),
	}
}

// variableTypeJSON is the JSON form of VariableType (Datatypes 2.53).
type variableTypeJSON struct {
	Name       string         `json:"name"`
	Instance   *string        `json:"instance,omitempty"`
	CustomData customDataJSON `json:"customData,omitempty"`
}

// encodeVariableType returns the JSON form of value.
func encodeVariableType(value types.VariableType) variableTypeJSON {
	return variableTypeJSON{
		Name:       text(value.Name()),
		Instance:   optionalText(value.Instance()),
		CustomData: optionalCustomData(value.CustomData()),
	}
}

// identifierString50 reads a field of type identifierString[0..50].
func identifierString50() valueParser[types.IdentifierString50] {
	return fromText("identifierString[0..50]", types.NewIdentifierString50)
}

// identifierString6 reads a field of type identifierString[0..6].
func identifierString6() valueParser[types.IdentifierString6] {
	return fromText("identifierString[0..6]", types.NewIdentifierString6)
}

// string1000 reads a field of type string[0..1000].
func string1000() valueParser[types.String1000] {
	return fromText("string[0..1000]", types.NewString1000)
}

// string16 reads a field of type string[0..16].
func string16() valueParser[types.String16] {
	return fromText("string[0..16]", types.NewString16)
}

// string2500 reads a field of type string[0..2500].
func string2500() valueParser[types.String2500] {
	return fromText("string[0..2500]", types.NewString2500)
}

// string500 reads a field of type string[0..500].
func string500() valueParser[types.String500] {
	return fromText("string[0..500]", types.NewString500)
}

// string64 reads a field of type string[0..64].
func string64() valueParser[types.String64] {
	return fromText("string[0..64]", types.NewString64)
}

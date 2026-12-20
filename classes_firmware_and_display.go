package ocpp201j

import (
	types "github.com/aasanchez/ocpp201types"
)

// readFirmwareType reads the fields of a FirmwareType.
func readFirmwareType(obj *object) types.FirmwareTypeFields {
	return types.FirmwareTypeFields{
		Location:           required(obj, "location", string512()),
		RetrieveDateTime:   required(obj, "retrieveDateTime", dateTime()),
		InstallDateTime:    optional(obj, "installDateTime", dateTime()),
		SigningCertificate: optional(obj, "signingCertificate", string5500()),
		Signature:          optional(obj, "signature", string800()),
		CustomData:         optional(obj, "customData", customData),
	}
}

// firmwareTypeJSON is the JSON form of FirmwareType (Datatypes 2.24).
type firmwareTypeJSON struct {
	Location           string         `json:"location"`
	RetrieveDateTime   string         `json:"retrieveDateTime"`
	InstallDateTime    *string        `json:"installDateTime,omitempty"`
	SigningCertificate *string        `json:"signingCertificate,omitempty"`
	Signature          *string        `json:"signature,omitempty"`
	CustomData         customDataJSON `json:"customData,omitempty"`
}

// encodeFirmwareType returns the JSON form of value.
func encodeFirmwareType(value types.FirmwareType) firmwareTypeJSON {
	return firmwareTypeJSON{
		Location:           text(value.Location()),
		RetrieveDateTime:   dateTimeText(value.RetrieveDateTime()),
		InstallDateTime:    optionalDateTime(value.InstallDateTime()),
		SigningCertificate: optionalText(value.SigningCertificate()),
		Signature:          optionalText(value.Signature()),
		CustomData:         optionalCustomData(value.CustomData()),
	}
}

// readMessageInfoType reads the fields of a MessageInfoType.
func readMessageInfoType(obj *object) types.MessageInfoTypeFields {
	return types.MessageInfoTypeFields{
		Id: required(obj, "id", integer),
		Priority: required(
			obj,
			"priority",
			fromText(
				"MessagePriorityEnumType",
				types.ParseMessagePriorityEnumType,
			),
		),
		State: optional(
			obj,
			"state",
			fromText("MessageStateEnumType", types.ParseMessageStateEnumType),
		),
		StartDateTime: optional(obj, "startDateTime", dateTime()),
		EndDateTime:   optional(obj, "endDateTime", dateTime()),
		TransactionId: optional(obj, "transactionId", identifierString36()),
		Message: required(
			obj,
			"message",
			class(
				"MessageContentType",
				"Datatypes 2.30",
				readMessageContentType,
				types.NewMessageContentType,
			),
		),
		Display: optional(
			obj,
			"display",
			class(
				"ComponentType",
				"Datatypes 2.16",
				readComponentType,
				types.NewComponentType,
			),
		),
		CustomData: optional(obj, "customData", customData),
	}
}

// messageInfoTypeJSON is the JSON form of MessageInfoType (Datatypes 2.31).
type messageInfoTypeJSON struct {
	Id            int32                  `json:"id"`
	Priority      string                 `json:"priority"`
	State         *string                `json:"state,omitempty"`
	StartDateTime *string                `json:"startDateTime,omitempty"`
	EndDateTime   *string                `json:"endDateTime,omitempty"`
	TransactionId *string                `json:"transactionId,omitempty"`
	Message       messageContentTypeJSON `json:"message"`
	Display       *componentTypeJSON     `json:"display,omitempty"`
	CustomData    customDataJSON         `json:"customData,omitempty"`
}

// encodeMessageInfoType returns the JSON form of value.
func encodeMessageInfoType(value types.MessageInfoType) messageInfoTypeJSON {
	return messageInfoTypeJSON{
		Id:            integerNumber(value.Id()),
		Priority:      enum(value.Priority()),
		State:         optionalEnum(value.State()),
		StartDateTime: optionalDateTime(value.StartDateTime()),
		EndDateTime:   optionalDateTime(value.EndDateTime()),
		TransactionId: optionalText(value.TransactionId()),
		Message:       encodeMessageContentType(value.Message()),
		Display:       optionalClass(value.Display(), encodeComponentType),
		CustomData:    optionalCustomData(value.CustomData()),
	}
}

// identifierString32 reads a field of type identifierString[0..32].
func identifierString32() valueParser[types.IdentifierString32] {
	return fromText("identifierString[0..32]", types.NewIdentifierString32)
}

// string800 reads a field of type string[0..800].
func string800() valueParser[types.String800] {
	return fromText("string[0..800]", types.NewString800)
}

package ocpp201j

import (
	types "github.com/aasanchez/ocpp201types"
)

// readAdditionalInfoType reads the fields of a AdditionalInfoType.
func readAdditionalInfoType(obj *object) types.AdditionalInfoTypeFields {
	return types.AdditionalInfoTypeFields{
		AdditionalIdToken: required(
			obj,
			"additionalIdToken",
			identifierString36(),
		),
		Type:       required(obj, "type", string50()),
		CustomData: optional(obj, "customData", customData),
	}
}

// additionalInfoTypeJSON is the JSON form of AdditionalInfoType (Datatypes
// 2.2).
type additionalInfoTypeJSON struct {
	AdditionalIdToken string         `json:"additionalIdToken"`
	Type              string         `json:"type"`
	CustomData        customDataJSON `json:"customData,omitempty"`
}

// encodeAdditionalInfoType returns the JSON form of value.
func encodeAdditionalInfoType(
	value types.AdditionalInfoType,
) additionalInfoTypeJSON {
	return additionalInfoTypeJSON{
		AdditionalIdToken: text(value.AdditionalIdToken()),
		Type:              text(value.Type()),
		CustomData:        optionalCustomData(value.CustomData()),
	}
}

// readAuthorizationData reads the fields of a AuthorizationData.
func readAuthorizationData(obj *object) types.AuthorizationDataFields {
	return types.AuthorizationDataFields{
		IdTokenInfo: optional(
			obj,
			"idTokenInfo",
			class(
				"IdTokenInfoType",
				"Datatypes 2.27",
				readIdTokenInfoType,
				types.NewIdTokenInfoType,
			),
		),
		IdToken: required(
			obj,
			"idToken",
			class(
				"IdTokenType",
				"Datatypes 2.28",
				readIdTokenType,
				types.NewIdTokenType,
			),
		),
		CustomData: optional(obj, "customData", customData),
	}
}

// authorizationDataJSON is the JSON form of AuthorizationData (Datatypes 2.4).
type authorizationDataJSON struct {
	IdTokenInfo *idTokenInfoTypeJSON `json:"idTokenInfo,omitempty"`
	IdToken     idTokenTypeJSON      `json:"idToken"`
	CustomData  customDataJSON       `json:"customData,omitempty"`
}

// encodeAuthorizationData returns the JSON form of value.
func encodeAuthorizationData(
	value types.AuthorizationData,
) authorizationDataJSON {
	return authorizationDataJSON{
		IdTokenInfo: optionalClass(value.IdTokenInfo(), encodeIdTokenInfoType),
		IdToken:     encodeIdTokenType(value.IdToken()),
		CustomData:  optionalCustomData(value.CustomData()),
	}
}

// readChargingStationType reads the fields of a ChargingStationType.
func readChargingStationType(obj *object) types.ChargingStationTypeFields {
	return types.ChargingStationTypeFields{
		SerialNumber:    optional(obj, "serialNumber", string25()),
		Model:           required(obj, "model", string20()),
		VendorName:      required(obj, "vendorName", string50()),
		FirmwareVersion: optional(obj, "firmwareVersion", string50()),
		Modem: optional(
			obj,
			"modem",
			class(
				"ModemType",
				"Datatypes 2.33",
				readModemType,
				alwaysValid(types.NewModemType),
			),
		),
		CustomData: optional(obj, "customData", customData),
	}
}

// chargingStationTypeJSON is the JSON form of ChargingStationType (Datatypes
// 2.13).
type chargingStationTypeJSON struct {
	SerialNumber    *string        `json:"serialNumber,omitempty"`
	Model           string         `json:"model"`
	VendorName      string         `json:"vendorName"`
	FirmwareVersion *string        `json:"firmwareVersion,omitempty"`
	Modem           *modemTypeJSON `json:"modem,omitempty"`
	CustomData      customDataJSON `json:"customData,omitempty"`
}

// encodeChargingStationType returns the JSON form of value.
func encodeChargingStationType(
	value types.ChargingStationType,
) chargingStationTypeJSON {
	return chargingStationTypeJSON{
		SerialNumber:    optionalText(value.SerialNumber()),
		Model:           text(value.Model()),
		VendorName:      text(value.VendorName()),
		FirmwareVersion: optionalText(value.FirmwareVersion()),
		Modem:           optionalClass(value.Modem(), encodeModemType),
		CustomData:      optionalCustomData(value.CustomData()),
	}
}

// readIdTokenInfoType reads the fields of a IdTokenInfoType.
func readIdTokenInfoType(obj *object) types.IdTokenInfoTypeFields {
	return types.IdTokenInfoTypeFields{
		Status: required(
			obj,
			"status",
			fromText(
				"AuthorizationStatusEnumType",
				types.ParseAuthorizationStatusEnumType,
			),
		),
		CacheExpiryDateTime: optional(obj, "cacheExpiryDateTime", dateTime()),
		ChargingPriority:    optional(obj, "chargingPriority", integer),
		Language1:           optional(obj, "language1", string8()),
		EvseId: optionalList(
			obj,
			"evseId",
			list("integer", "0..*", integer),
		),
		Language2: optional(obj, "language2", string8()),
		GroupIdToken: optional(
			obj,
			"groupIdToken",
			class(
				"IdTokenType",
				"Datatypes 2.28",
				readIdTokenType,
				types.NewIdTokenType,
			),
		),
		PersonalMessage: optional(
			obj,
			"personalMessage",
			class(
				"MessageContentType",
				"Datatypes 2.30",
				readMessageContentType,
				types.NewMessageContentType,
			),
		),
		CustomData: optional(obj, "customData", customData),
	}
}

// idTokenInfoTypeJSON is the JSON form of IdTokenInfoType (Datatypes 2.27).
type idTokenInfoTypeJSON struct {
	Status              string                  `json:"status"`
	CacheExpiryDateTime *string                 `json:"cacheExpiryDateTime,omitempty"`
	ChargingPriority    *int32                  `json:"chargingPriority,omitempty"`
	Language1           *string                 `json:"language1,omitempty"`
	EvseId              []int32                 `json:"evseId,omitempty"`
	Language2           *string                 `json:"language2,omitempty"`
	GroupIdToken        *idTokenTypeJSON        `json:"groupIdToken,omitempty"`
	PersonalMessage     *messageContentTypeJSON `json:"personalMessage,omitempty"`
	CustomData          customDataJSON          `json:"customData,omitempty"`
}

// encodeIdTokenInfoType returns the JSON form of value.
func encodeIdTokenInfoType(value types.IdTokenInfoType) idTokenInfoTypeJSON {
	return idTokenInfoTypeJSON{
		Status:              enum(value.Status()),
		CacheExpiryDateTime: optionalDateTime(value.CacheExpiryDateTime()),
		ChargingPriority:    optionalInteger(value.ChargingPriority()),
		Language1:           optionalText(value.Language1()),
		EvseId:              listOf(value.EvseId(), integerNumber),
		Language2:           optionalText(value.Language2()),
		GroupIdToken: optionalClass(
			value.GroupIdToken(),
			encodeIdTokenType,
		),
		PersonalMessage: optionalClass(
			value.PersonalMessage(),
			encodeMessageContentType,
		),
		CustomData: optionalCustomData(value.CustomData()),
	}
}

// readIdTokenType reads the fields of a IdTokenType.
func readIdTokenType(obj *object) types.IdTokenTypeFields {
	return types.IdTokenTypeFields{
		IdToken: required(obj, "idToken", identifierString36()),
		Type: required(
			obj,
			"type",
			fromText("IdTokenEnumType", types.ParseIdTokenEnumType),
		),
		AdditionalInfo: optionalList(
			obj,
			"additionalInfo",
			list(
				"AdditionalInfoType",
				"0..*",
				class(
					"AdditionalInfoType",
					"Datatypes 2.2",
					readAdditionalInfoType,
					alwaysValid(types.NewAdditionalInfoType),
				),
			),
		),
		CustomData: optional(obj, "customData", customData),
	}
}

// idTokenTypeJSON is the JSON form of IdTokenType (Datatypes 2.28).
type idTokenTypeJSON struct {
	IdToken        string                   `json:"idToken"`
	Type           string                   `json:"type"`
	AdditionalInfo []additionalInfoTypeJSON `json:"additionalInfo,omitempty"`
	CustomData     customDataJSON           `json:"customData,omitempty"`
}

// encodeIdTokenType returns the JSON form of value.
func encodeIdTokenType(value types.IdTokenType) idTokenTypeJSON {
	return idTokenTypeJSON{
		IdToken: text(value.IdToken()),
		Type:    enum(value.Type()),
		AdditionalInfo: listOf(
			value.AdditionalInfo(),
			encodeAdditionalInfoType,
		),
		CustomData: optionalCustomData(value.CustomData()),
	}
}

// readMessageContentType reads the fields of a MessageContentType.
func readMessageContentType(obj *object) types.MessageContentTypeFields {
	return types.MessageContentTypeFields{
		Format: required(
			obj,
			"format",
			fromText("MessageFormatEnumType", types.ParseMessageFormatEnumType),
		),
		Language:   optional(obj, "language", string8()),
		Content:    required(obj, "content", string512()),
		CustomData: optional(obj, "customData", customData),
	}
}

// messageContentTypeJSON is the JSON form of MessageContentType (Datatypes
// 2.30).
type messageContentTypeJSON struct {
	Format     string         `json:"format"`
	Language   *string        `json:"language,omitempty"`
	Content    string         `json:"content"`
	CustomData customDataJSON `json:"customData,omitempty"`
}

// encodeMessageContentType returns the JSON form of value.
func encodeMessageContentType(
	value types.MessageContentType,
) messageContentTypeJSON {
	return messageContentTypeJSON{
		Format:     enum(value.Format()),
		Language:   optionalText(value.Language()),
		Content:    text(value.Content()),
		CustomData: optionalCustomData(value.CustomData()),
	}
}

// readModemType reads the fields of a ModemType.
func readModemType(obj *object) types.ModemTypeFields {
	return types.ModemTypeFields{
		Iccid:      optional(obj, "iccid", identifierString20()),
		Imsi:       optional(obj, "imsi", identifierString20()),
		CustomData: optional(obj, "customData", customData),
	}
}

// modemTypeJSON is the JSON form of ModemType (Datatypes 2.33).
type modemTypeJSON struct {
	Iccid      *string        `json:"iccid,omitempty"`
	Imsi       *string        `json:"imsi,omitempty"`
	CustomData customDataJSON `json:"customData,omitempty"`
}

// encodeModemType returns the JSON form of value.
func encodeModemType(value types.ModemType) modemTypeJSON {
	return modemTypeJSON{
		Iccid:      optionalText(value.Iccid()),
		Imsi:       optionalText(value.Imsi()),
		CustomData: optionalCustomData(value.CustomData()),
	}
}

// readOCSPRequestDataType reads the fields of a OCSPRequestDataType.
func readOCSPRequestDataType(obj *object) types.OCSPRequestDataTypeFields {
	return types.OCSPRequestDataTypeFields{
		HashAlgorithm: required(
			obj,
			"hashAlgorithm",
			fromText("HashAlgorithmEnumType", types.ParseHashAlgorithmEnumType),
		),
		IssuerNameHash: required(obj, "issuerNameHash", identifierString128()),
		IssuerKeyHash:  required(obj, "issuerKeyHash", string128()),
		SerialNumber:   required(obj, "serialNumber", identifierString40()),
		ResponderURL:   required(obj, "responderURL", string512()),
		CustomData:     optional(obj, "customData", customData),
	}
}

// ocspRequestDataTypeJSON is the JSON form of OCSPRequestDataType (Datatypes
// 2.36).
type ocspRequestDataTypeJSON struct {
	HashAlgorithm  string         `json:"hashAlgorithm"`
	IssuerNameHash string         `json:"issuerNameHash"`
	IssuerKeyHash  string         `json:"issuerKeyHash"`
	SerialNumber   string         `json:"serialNumber"`
	ResponderURL   string         `json:"responderURL"`
	CustomData     customDataJSON `json:"customData,omitempty"`
}

// encodeOCSPRequestDataType returns the JSON form of value.
func encodeOCSPRequestDataType(
	value types.OCSPRequestDataType,
) ocspRequestDataTypeJSON {
	return ocspRequestDataTypeJSON{
		HashAlgorithm:  enum(value.HashAlgorithm()),
		IssuerNameHash: text(value.IssuerNameHash()),
		IssuerKeyHash:  text(value.IssuerKeyHash()),
		SerialNumber:   text(value.SerialNumber()),
		ResponderURL:   text(value.ResponderURL()),
		CustomData:     optionalCustomData(value.CustomData()),
	}
}

// readStatusInfoType reads the fields of a StatusInfoType.
func readStatusInfoType(obj *object) types.StatusInfoTypeFields {
	return types.StatusInfoTypeFields{
		ReasonCode:     required(obj, "reasonCode", string20()),
		AdditionalInfo: optional(obj, "additionalInfo", string512()),
		CustomData:     optional(obj, "customData", customData),
	}
}

// statusInfoTypeJSON is the JSON form of StatusInfoType (Datatypes 2.47).
type statusInfoTypeJSON struct {
	ReasonCode     string         `json:"reasonCode"`
	AdditionalInfo *string        `json:"additionalInfo,omitempty"`
	CustomData     customDataJSON `json:"customData,omitempty"`
}

// encodeStatusInfoType returns the JSON form of value.
func encodeStatusInfoType(value types.StatusInfoType) statusInfoTypeJSON {
	return statusInfoTypeJSON{
		ReasonCode:     text(value.ReasonCode()),
		AdditionalInfo: optionalText(value.AdditionalInfo()),
		CustomData:     optionalCustomData(value.CustomData()),
	}
}

// identifierString128 reads a field of type identifierString[0..128].
func identifierString128() valueParser[types.IdentifierString128] {
	return fromText("identifierString[0..128]", types.NewIdentifierString128)
}

// identifierString20 reads a field of type identifierString[0..20].
func identifierString20() valueParser[types.IdentifierString20] {
	return fromText("identifierString[0..20]", types.NewIdentifierString20)
}

// identifierString36 reads a field of type identifierString[0..36].
func identifierString36() valueParser[types.IdentifierString36] {
	return fromText("identifierString[0..36]", types.NewIdentifierString36)
}

// identifierString40 reads a field of type identifierString[0..40].
func identifierString40() valueParser[types.IdentifierString40] {
	return fromText("identifierString[0..40]", types.NewIdentifierString40)
}

// string128 reads a field of type string[0..128].
func string128() valueParser[types.String128] {
	return fromText("string[0..128]", types.NewString128)
}

// string20 reads a field of type string[0..20].
func string20() valueParser[types.String20] {
	return fromText("string[0..20]", types.NewString20)
}

// string25 reads a field of type string[0..25].
func string25() valueParser[types.String25] {
	return fromText("string[0..25]", types.NewString25)
}

// string255 reads a field of type string[0..255].
func string255() valueParser[types.String255] {
	return fromText("string[0..255]", types.NewString255)
}

// string50 reads a field of type string[0..50].
func string50() valueParser[types.String50] {
	return fromText("string[0..50]", types.NewString50)
}

// string512 reads a field of type string[0..512].
func string512() valueParser[types.String512] {
	return fromText("string[0..512]", types.NewString512)
}

// string5500 reads a field of type string[0..5500].
func string5500() valueParser[types.String5500] {
	return fromText("string[0..5500]", types.NewString5500)
}

// string8 reads a field of type string[0..8].
func string8() valueParser[types.String8] {
	return fromText("string[0..8]", types.NewString8)
}

package ocpp201j

import (
	types "github.com/aasanchez/ocpp201types"
)

// readCertificateHashDataChainType reads the fields of a
// CertificateHashDataChainType.
func readCertificateHashDataChainType(
	obj *object,
) types.CertificateHashDataChainTypeFields {
	return types.CertificateHashDataChainTypeFields{
		CertificateType: required(
			obj,
			"certificateType",
			fromText(
				"GetCertificateIdUseEnumType",
				types.ParseGetCertificateIdUseEnumType,
			),
		),
		CertificateHashData: required(
			obj,
			"certificateHashData",
			class(
				"CertificateHashDataType",
				"Datatypes 2.6",
				readCertificateHashDataType,
				types.NewCertificateHashDataType,
			),
		),
		ChildCertificateHashData: optionalList(
			obj,
			"childCertificateHashData",
			list(
				"CertificateHashDataType",
				"0..4",
				class(
					"CertificateHashDataType",
					"Datatypes 2.6",
					readCertificateHashDataType,
					types.NewCertificateHashDataType,
				),
			),
		),
		CustomData: optional(obj, "customData", customData),
	}
}

// certificateHashDataChainTypeJSON is the JSON form of
// CertificateHashDataChainType (Datatypes 2.5).
type certificateHashDataChainTypeJSON struct {
	CertificateType          string                        `json:"certificateType"`
	CertificateHashData      certificateHashDataTypeJSON   `json:"certificateHashData"`
	ChildCertificateHashData []certificateHashDataTypeJSON `json:"childCertificateHashData,omitempty"`
	CustomData               customDataJSON                `json:"customData,omitempty"`
}

// encodeCertificateHashDataChainType returns the JSON form of value.
func encodeCertificateHashDataChainType(
	value types.CertificateHashDataChainType,
) certificateHashDataChainTypeJSON {
	return certificateHashDataChainTypeJSON{
		CertificateType: enum(value.CertificateType()),
		CertificateHashData: encodeCertificateHashDataType(
			value.CertificateHashData(),
		),
		ChildCertificateHashData: listOf(
			value.ChildCertificateHashData(),
			encodeCertificateHashDataType,
		),
		CustomData: optionalCustomData(value.CustomData()),
	}
}

// string10000 reads a field of type string[0..10000].
func string10000() valueParser[types.String10000] {
	return fromText("string[0..10000]", types.NewString10000)
}

// string5600 reads a field of type string[0..5600].
func string5600() valueParser[types.String5600] {
	return fromText("string[0..5600]", types.NewString5600)
}

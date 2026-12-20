package ocpp201j

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = ErrorCode("")

// errorCodeRule is the rule of Table 7 for the ErrorCode element.
const errorCodeRule = "This field MUST contain a string from the RPC " +
	"Framework Error Codes table."

// ErrorCode is the errorCode of a [CallError]: "This field MUST contain a
// string from the RPC Framework Error Codes table." The table is Table 8,
// Valid Error Codes: "The following table contains all the allowed error
// codes for the OCPP RPC Framework."
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: OCPP 2.0.1 Part 4, section 4.3, Tables 7 and 8.
type ErrorCode string

// [ErrorCode] values, as defined in OCPP 2.0.1 Part 4, section 4.3, Table 8.
// The values keep the spelling of the spec, which is the wire format.
const (
	// ErrorCodeFormatViolation is "FormatViolation": "Payload for Action is
	// syntactically incorrect".
	ErrorCodeFormatViolation ErrorCode = "FormatViolation"
	// ErrorCodeGenericError is "GenericError": "Any other error not covered
	// by the more specific error codes in this table".
	ErrorCodeGenericError ErrorCode = "GenericError"
	// ErrorCodeInternalError is "InternalError": "An internal error occurred
	// and the receiver was not able to process the requested Action
	// successfully".
	ErrorCodeInternalError ErrorCode = "InternalError"
	// ErrorCodeMessageTypeNotSupported is "MessageTypeNotSupported": "A
	// message with an Message Type Number received that is not supported by
	// this implementation."
	//
	// Deprecated: errata 2026-09, item 4.2, marks it "(deprecated)": a
	// message with a Message Type Number that is not supported is ignored
	// (section 4.1.3, errata item 4.1), not answered. See
	// [ErrUnsupportedMessageType]. The value stays valid, because Table 8
	// still lists it.
	ErrorCodeMessageTypeNotSupported ErrorCode = "MessageTypeNotSupported"
	// ErrorCodeNotImplemented is "NotImplemented": "Requested Action is not
	// known by receiver".
	ErrorCodeNotImplemented ErrorCode = "NotImplemented"
	// ErrorCodeNotSupported is "NotSupported": "Requested Action is
	// recognized but not supported by the receiver".
	ErrorCodeNotSupported ErrorCode = "NotSupported"
	// ErrorCodeOccurrenceConstraintViolation is
	// "OccurrenceConstraintViolation": "Payload for Action is syntactically
	// correct but at least one of the fields violates occurrence
	// constraints".
	ErrorCodeOccurrenceConstraintViolation ErrorCode = "OccurrenceConstraintViolation"
	// ErrorCodePropertyConstraintViolation is "PropertyConstraintViolation":
	// "Payload is syntactically correct but at least one field contains an
	// invalid value".
	ErrorCodePropertyConstraintViolation ErrorCode = "PropertyConstraintViolation"
	// ErrorCodeProtocolError is "ProtocolError": "Payload for Action is not
	// conform the PDU structure".
	ErrorCodeProtocolError ErrorCode = "ProtocolError"
	// ErrorCodeRpcFrameworkError is "RpcFrameworkError": "Content of the
	// call is not a valid RPC Request, for example: MessageId could not be
	// read."
	ErrorCodeRpcFrameworkError ErrorCode = "RpcFrameworkError"
	// ErrorCodeSecurityError is "SecurityError": "During the processing of
	// Action a security issue occurred preventing receiver from completing
	// the Action successfully".
	ErrorCodeSecurityError ErrorCode = "SecurityError"
	// ErrorCodeTypeConstraintViolation is "TypeConstraintViolation": "Payload
	// for Action is syntactically correct but at least one of the fields
	// violates data type constraints (e.g. "somestring": 12)".
	ErrorCodeTypeConstraintViolation ErrorCode = "TypeConstraintViolation"
)

// IsValid reports whether the value is one of the [ErrorCode] values in
// OCPP 2.0.1 Part 4, Table 8.
func (e ErrorCode) IsValid() bool {
	switch e {
	case ErrorCodeFormatViolation,
		ErrorCodeGenericError,
		ErrorCodeInternalError,
		ErrorCodeMessageTypeNotSupported,
		ErrorCodeNotImplemented,
		ErrorCodeNotSupported,
		ErrorCodeOccurrenceConstraintViolation,
		ErrorCodePropertyConstraintViolation,
		ErrorCodeProtocolError,
		ErrorCodeRpcFrameworkError,
		ErrorCodeSecurityError,
		ErrorCodeTypeConstraintViolation:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (e ErrorCode) String() string {
	return string(e)
}

// ParseErrorCode returns the [ErrorCode] whose value is exactly input, as
// spelled in OCPP 2.0.1 Part 4, Table 8. The match is case-sensitive and
// input is not trimmed. For example, ParseErrorCode("NotSupported") returns
// ErrorCodeNotSupported, but ParseErrorCode("notSupported") returns an error.
//
// It returns a [*ValidationError] with Field "ErrorCode" that wraps
// [ErrInvalidMessage] if input is not one of the ErrorCode values.
func ParseErrorCode(input string) (ErrorCode, error) {
	code := ErrorCode(input)
	if !code.IsValid() {
		return "", invalid(fieldErrorCode, input, errorCodeRule, section423)
	}

	return code, nil
}

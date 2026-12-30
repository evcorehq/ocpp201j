package ocpp201j

import (
	"errors"
	"strings"
)

// PayloadError describes one field of a Payload that breaks a rule of
// OCPP 2.0.1, as [DecodeRequest], [DecodeResponse], [EncodeRequest] and
// [EncodeResponse] find it. It names the ErrorCode of Table 8
// that describes the fault, so that the receiver of a [Call] can answer with
// a correct [CallError]:
//
//	if payloadErr, ok := errors.AsType[*ocpp201j.PayloadError](err); ok {
//		callError, _ := ocpp201j.NewCallError(
//			call.MessageId(), payloadErr.ErrorCode, "",
//			json.RawMessage(`{}`),
//		)
//		// Send callError.
//	}
//
// The ErrorCode is one of five values of Table 8:
//   - [ErrorCodeFormatViolation]: the Payload is not valid JSON encoded
//     with UTF-8, or not a JSON object.
//   - [ErrorCodeProtocolError]: the Payload, or an object in it, has a
//     field that its schema does not define. Section 9: "In the JSON schema
//     files all classes have the attribute additionalProperties set to
//     false, such that a JSON parser will not accept any other properties
//     in the message." customData is the only class that allows other
//     properties.
//   - [ErrorCodeTypeConstraintViolation]: a field has the wrong JSON type,
//     for example a string where the field type is integer, or an optional
//     field holds null, {} or [] (section 4.1.5).
//   - [ErrorCodeOccurrenceConstraintViolation]: a required field is
//     missing, or a list has fewer or more items than its cardinality
//     allows.
//   - [ErrorCodePropertyConstraintViolation]: a field has a value that its
//     type or its message does not allow, for example a string[0..20] of 21
//     characters or a status that is not in its enumeration.
//
// The package only reports the fault. Whether to send a CallError is the
// decision of the application.
//
// A decode function can return one error that joins several *PayloadError
// values, one for each field that breaks a rule. An error joins at most 100
// of them: a Payload of 1 MiB can break a rule hundreds of thousands of times.
// errors.AsType returns the first one.
//
// A *PayloadError wraps [ErrInvalidMessage], and also the
// *ocpp201types.ValidationError that reports the fault when ocpp201types or
// ocpp201messages found it.
//
// PayloadError is not an OCPP type: the spec defines no error type.
type PayloadError struct {
	// Field is the path of the field in the Payload, with the field names
	// of OCPP 2.0.1, for example "idTokenInfo.status" or
	// "meterValue[0].sampledValue[1].value". It is empty for a rule about
	// the whole Payload.
	Field string
	// Value is the rejected JSON value, exactly as received and with no
	// length limit. It is empty when the field is missing.
	//
	// Error does not include Value, for the reason given at
	// [ValidationError].
	Value string
	// ErrorCode is the value of Table 8 that describes the fault.
	ErrorCode ErrorCode
	// Rule is the exact spec text of the rule that the value breaks: the
	// field type, such as "string[0..20]" or "integer", for a wrong JSON
	// type; "Required" for a missing field; the cardinality, such as
	// "0..4", for a list with too many items; the rule of ocpp201types or
	// ocpp201messages for a wrong value.
	Rule string
	// Section is the specification and section that state the rule, for
	// example "OCPP 2.0.1 Part 2, Messages 1.2.1" or "OCPP 2.0.1 Part 4
	// section 9".
	Section string
	// Err is [ErrInvalidMessage] when this package found the fault, or the
	// *ocpp201types.ValidationError of ocpp201types or ocpp201messages.
	Err error
}

// Error returns the error in the form
// "field: invalid OCPP-J payload (ErrorCode, N bytes): rule (section)",
// where N is the length of Value. It leaves out the parts that are empty,
// and the length when Value is empty. It writes the rule as
// [ValidationError.Error] does, and never includes the rejected value.
func (e *PayloadError) Error() string {
	var text strings.Builder

	if e.Field != "" {
		text.WriteString(e.Field)
		text.WriteString(": ")
	}

	text.WriteString("invalid OCPP-J payload (")
	text.WriteString(e.ErrorCode.String())

	if e.Value != "" {
		text.WriteString(", " + byteCount(len(e.Value)))
	}

	text.WriteString(")")

	if rule := errorRule(e.Rule); rule != "" {
		text.WriteString(": ")
		text.WriteString(rule)
	}

	if e.Section != "" {
		text.WriteString(" (" + e.Section + ")")
	}

	return text.String()
}

// Unwrap returns [ErrInvalidMessage] and Err, so that [errors.Is] finds
// ErrInvalidMessage, and the error of ocpp201types when there is one.
func (e *PayloadError) Unwrap() []error {
	if e.Err == nil || errors.Is(e.Err, ErrInvalidMessage) {
		return []error{ErrInvalidMessage}
	}

	return []error{ErrInvalidMessage, e.Err}
}

package ocpp201j

import (
	"bytes"
	"encoding/json"
	"errors"
)

// CallError is a CALLERROR message (MessageTypeId 4): the response to a
// [Call] that could not be handled. Section 4.2.3: "A CALLERROR always
// consists of 5 elements: The standard elements MessageTypeId and
// MessageId, an errorCode string, an errorDescription string and an
// errorDetails object."
//
//	[<MessageTypeId>, "<MessageId>", "<errorCode>", "<errorDescription>",
//	 {<errorDetails>}]
//
// Section 4.2.3 uses a CALLERROR in two situations only: "An error occurred
// during the transport of the message", and "The call is received but the
// content of the call does not meet the requirements for a proper message."
// "When also the MessageId cannot be read, the CALLERROR SHALL contain "-1"
// as MessageId." Whether and when to send a CallError is the decision of the
// application.
//
// A CallError is immutable: build it with [NewCallError] or [Parse], and
// read it with its methods. The zero value is not a valid CallError.
//
// Spec: OCPP 2.0.1 Part 4, section 4.2.3, Tables 7 and 8.
type CallError struct {
	messageId        MessageId
	errorCode        ErrorCode
	errorDescription string
	errorDetails     json.RawMessage
}

// NewCallError returns the [CallError] with the given MessageId, ErrorCode,
// ErrorDescription and ErrorDetails. The MessageId must be the one of the
// CALL it answers (Table 7). NewCallError keeps a copy of errorDetails.
//
// The ErrorDescription "Should be filled in if possible, otherwise a clear
// empty string "".", with at most 255 characters. The ErrorDetails
// "describes error details in an undefined way. If there are no error
// details you MUST fill in an empty object {}."
//
// It returns one error that joins a [*ValidationError] wrapping
// [ErrInvalidMessage] for each argument that breaks a rule:
//   - Field "ErrorCode" if errorCode is not one of the values of Table 8.
//   - Field "ErrorDescription" if errorDescription is not valid UTF-8
//     (section 4.1.2) or has more than 255 characters (Table 7).
//   - Field "ErrorDetails" if errorDetails is not valid JSON encoded with
//     UTF-8 (section 4.1.2), or is not a JSON object (Table 7). null is not
//     an object.
func NewCallError(
	messageId MessageId,
	errorCode ErrorCode,
	errorDescription string,
	errorDetails json.RawMessage,
) (CallError, error) {
	var codeErr error
	if !errorCode.IsValid() {
		codeErr = invalid(
			fieldErrorCode, errorCode.String(), errorCodeRule, section423,
		)
	}

	err := errors.Join(
		codeErr,
		checkErrorDescription(errorDescription),
		checkErrorDetails(errorDetails),
	)
	if err != nil {
		return CallError{}, err
	}

	return CallError{
		messageId:        messageId,
		errorCode:        errorCode,
		errorDescription: errorDescription,
		errorDetails:     bytes.Clone(errorDetails),
	}, nil
}

// MessageType returns [MessageTypeCallError].
func (CallError) MessageType() MessageType {
	return MessageTypeCallError
}

// MessageId returns the message ID of the CallError, the one of the CALL it
// answers (section 4.1.4), or "-1" when the MessageId of that CALL could
// not be read (section 4.2.3).
func (c CallError) MessageId() MessageId {
	return c.messageId
}

// ErrorCode returns the errorCode of the CallError, one of the values of
// Table 8.
func (c CallError) ErrorCode() ErrorCode {
	return c.errorCode
}

// ErrorDescription returns the errorDescription of the CallError. It can be
// the empty string (Table 7).
func (c CallError) ErrorDescription() string {
	return c.errorDescription
}

// ErrorDetails returns a copy of the errorDetails of the CallError: "This
// JSON object describes error details in an undefined way" (Table 7).
func (c CallError) ErrorDetails() json.RawMessage {
	return bytes.Clone(c.errorDetails)
}

// MarshalJSON returns the CallError as a JSON array:
//
//	[4, "<MessageId>", "<errorCode>", "<errorDescription>", {<errorDetails>}]
func (c CallError) MarshalJSON() ([]byte, error) {
	return marshalArray(
		MessageTypeCallError,
		c.messageId.value,
		c.errorCode,
		c.errorDescription,
		c.errorDetails,
	)
}

func (CallError) message() {}

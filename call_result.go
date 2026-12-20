package ocpp201j

import (
	"bytes"
	"encoding/json"
)

// CallResult is a CALLRESULT message (MessageTypeId 3): the response to a
// [Call] that "can be handled correctly". Section 4.2.2: "A CALLRESULT
// always consists of 3 elements: The standard elements MessageTypeId and
// MessageId and a payload, containing the response to the Action in the
// original Call."
//
//	[<MessageTypeId>, "<MessageId>", {<Payload>}]
//
// A CallResult does not carry the Action. "A client can match the Response
// (CALLRESULT) with the Request (CALL) via the MessageId field" (section
// 4.1.6); matching the two is the work of the application.
//
// "Error situations that are covered by the definition of the OCPP response
// definition are not considered errors in this context. They are regular
// results and as such will be treated as a normal CALLRESULT, even if the
// result is undesirable for the recipient." For example, an
// AuthorizeResponse with the status Invalid is a CallResult, not a
// [CallError].
//
// A CallResult is immutable: build it with [NewCallResult] or [Parse], and
// read it with its methods. The zero value is not a valid CallResult.
//
// Spec: OCPP 2.0.1 Part 4, section 4.2.2, Table 6.
type CallResult struct {
	messageId MessageId
	payload   json.RawMessage
}

// NewCallResult returns the [CallResult] with the given MessageId and
// Payload. The MessageId must be the one of the CALL it answers: "This MUST
// be the exact same ID that is in the call request so that the recipient
// can match request and result." NewCallResult keeps a copy of payload.
//
// It returns a [*ValidationError] with Field "Payload" that wraps
// [ErrInvalidMessage] if payload is not valid JSON encoded with UTF-8
// (section 4.1.2), or is not a JSON object or null (section 4.1.5). Section
// 4.1.5 calls the empty object {} good practice for a message without a
// payload.
func NewCallResult(
	messageId MessageId,
	payload json.RawMessage,
) (CallResult, error) {
	payloadErr := checkPayload(payload)
	if payloadErr != nil {
		return CallResult{}, payloadErr
	}

	return CallResult{
		messageId: messageId,
		payload:   bytes.Clone(payload),
	}, nil
}

// MessageType returns [MessageTypeCallResult].
func (CallResult) MessageType() MessageType {
	return MessageTypeCallResult
}

// MessageId returns the message ID of the CallResult, the one of the CALL
// it answers (section 4.1.4).
func (c CallResult) MessageId() MessageId {
	return c.messageId
}

// Payload returns a copy of the Payload of the CallResult: "JSON Payload of
// the action" (Table 6).
func (c CallResult) Payload() json.RawMessage {
	return bytes.Clone(c.payload)
}

// MarshalJSON returns the CallResult as a JSON array:
//
//	[3, "<MessageId>", {<Payload>}]
func (c CallResult) MarshalJSON() ([]byte, error) {
	return marshalArray(MessageTypeCallResult, c.messageId.value, c.payload)
}

func (CallResult) message() {}

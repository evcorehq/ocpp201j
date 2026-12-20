package ocpp201j

import (
	"bytes"
	"encoding/json"
	"errors"
)

// Call is a CALL message (MessageTypeId 2): a request. Section 4.2.1: "A
// CALL always consists of 4 elements: The standard elements MessageTypeId
// and MessageId, a specific Action that is required on the other side and a
// payload, the arguments to the Action."
//
//	[<MessageTypeId>, "<MessageId>", "<Action>", {<Payload>}]
//
// A Call is immutable: build it with [NewCall] or [Parse], and read it with
// its methods. The zero value is not a valid Call.
//
// Spec: OCPP 2.0.1 Part 4, section 4.2.1, Table 5.
type Call struct {
	messageId MessageId
	action    Action
	payload   json.RawMessage
}

// NewCall returns the [Call] with the given MessageId, Action and Payload.
// NewCall keeps a copy of payload.
//
// It returns one error that joins a [*ValidationError] wrapping
// [ErrInvalidMessage] for each argument that breaks a rule:
//   - Field "Action" if action is not valid UTF-8 (section 4.1.2).
//   - Field "Payload" if payload is not valid JSON encoded with UTF-8
//     (section 4.1.2), or is not a JSON object or null (section 4.1.5).
//
// Section 4.1.5 calls the empty object {} good practice for a message
// without a payload: "Null usually represents something undefined, which
// is not the same as empty, and also {} is shorter." [EncodeRequest] and
// [EncodeResponse] always write {}.
//
// NewCall accepts any Action, also one that is not one of the 64 messages of
// OCPP 2.0.1: see [Action.IsValid].
func NewCall(
	messageId MessageId,
	action Action,
	payload json.RawMessage,
) (Call, error) {
	err := errors.Join(
		checkText(fieldAction, string(action)),
		checkPayload(payload),
	)
	if err != nil {
		return Call{}, err
	}

	return Call{
		messageId: messageId,
		action:    action,
		payload:   bytes.Clone(payload),
	}, nil
}

// MessageType returns [MessageTypeCall].
func (Call) MessageType() MessageType {
	return MessageTypeCall
}

// MessageId returns the message ID of the Call. A CallResult or CallError
// that answers this Call carries the same MessageId (section 4.1.4).
func (c Call) MessageId() MessageId {
	return c.messageId
}

// Action returns the Action of the Call: "The name of the remote procedure
// or action" (Table 5).
func (c Call) Action() Action {
	return c.action
}

// Payload returns a copy of the Payload of the Call: "JSON Payload of the
// action" (Table 5).
func (c Call) Payload() json.RawMessage {
	return bytes.Clone(c.payload)
}

// MarshalJSON returns the Call as a JSON array:
//
//	[2, "<MessageId>", "<Action>", {<Payload>}]
func (c Call) MarshalJSON() ([]byte, error) {
	return marshalArray(
		MessageTypeCall, c.messageId.value, c.action, c.payload,
	)
}

func (Call) message() {}

// Package ocpp201j implements OCPP-J for OCPP 2.0.1: Part 4 of the Open
// Charge Point Protocol 2.0.1, "JSON over WebSockets implementation guide".
//
// A Charging Station and a CSMS exchange three kinds of message, each a JSON
// array (Part 4, section 4.2):
//
//	CALL:       [2, "<MessageId>", "<Action>", {<Payload>}]
//	CALLRESULT: [3, "<MessageId>", {<Payload>}]
//	CALLERROR:  [4, "<MessageId>", "<errorCode>", "<errorDescription>",
//	             {<errorDetails>}]
//
// [Parse] reads a message and returns a [Call], a [CallResult] or a
// [CallError]. [NewCall], [NewCallResult] and [NewCallError] build one, and
// [json.Marshal] writes it as a JSON array. The spec concepts are Go types:
// [MessageType] (Table 3), [MessageId] (Table 4), [Action] (Table 5) and
// [ErrorCode] (Table 8).
//
// # A CALL and its response
//
// A [CallResult] or [CallError] answers the [Call] with the same [MessageId]
// (section 4.1.4). A CallResult does not carry the Action, so the receiver
// must remember which Action each MessageId belongs to (section 4.1.6).
//
// # The rules of a message
//
// The whole message must be valid JSON encoded with UTF-8 (section 4.1.2).
// The Payload of a CALL or CALLRESULT is a JSON object, or null when there
// is no payload; the spec calls the empty object {} good practice (section
// 4.1.5). The errorDescription of a CALLERROR has at most 255 characters,
// and its errorDetails is always a JSON object: {} when there are no
// details (Table 7).
//
// # Errors
//
// Every rule that a message breaks is reported as a [*ValidationError] with
// the element, the exact spec text of the rule and its section. It wraps
// [ErrInvalidMessage], or [ErrUnsupportedMessageType] for a MessageTypeId
// that is not 2, 3 or 4: section 4.1.3, as errata 2026-09 item 4.1 corrects
// it, says to ignore such a message. The package never panics, logs or
// exits.
//
// # Scope
//
// The package checks only what Part 4 states about a single message. It
// does not open or manage WebSocket connections, keep track of the CALLs in
// progress, apply timeouts or decide when to send a CALLERROR: that is the
// work of the application. The rules of the OCPP 2.0.1 messages and
// datatypes (Part 2) belong to github.com/aasanchez/ocpp201messages and
// github.com/aasanchez/ocpp201types. Signed messages (section 7) are
// optional, and this package does not implement them.
package ocpp201j

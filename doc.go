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
// # Payloads
//
// [DecodeRequest] reads the Payload of a Call into the Request of its
// Action, and [DecodeResponse] reads the Payload of a CallResult into the
// Response of the Action of the Call it answers. The types are those of
// github.com/aasanchez/ocpp201messages. [EncodeRequest] and
// [EncodeResponse] write such a message as JSON, for [NewCall] and
// [NewCallResult]. The application chooses the type from the Action:
//
//	request, err := ocpp201j.DecodeRequest[bootnotification.Request](
//		call.Payload(),
//	)
//
// Decoding checks the JSON form of the Payload against the JSON schemas of
// Part 3: every required field is present, no field is undefined (section
// 9; customData may hold any other property), no optional field is null,
// {} or [] (section 4.1.5), each field has the JSON type of its field type
// and each list has the number of items of its cardinality. It then builds
// the message with the constructors of ocpp201types and ocpp201messages,
// which check the rules of Part 2. Each fault is a [*PayloadError] that
// names the ErrorCode of Table 8 to answer with.
//
// # Signed messages
//
// [Sign] wraps a [Call] in the signed message of section 7.1: the Action
// gets "-Signed" appended, and the Payload becomes a JWS in the Flattened
// JWS JSON Serialization (RFC 7515), signed with ES256, RS256 or RS384
// (section 7.3). [ExtractSigned] returns the encapsulated normal Call and
// its [Signature]; [Signature.Verify] checks the signature with the public
// key of the signer. Section 7.2 makes that check optional. The signatures
// use only the Go standard library.
//
// Section 7 leaves three points open, and the package reads them this way:
//   - The signed message keeps the 4 elements of section 4.2.1. The
//     "{<Extension>}" element of the format in section 7.1 appears nowhere
//     else in Part 4, and errata 2026-09 item 4.3 removes the extension
//     fallback mechanism, so the package does not add it.
//   - A CALLRESULT or CALLERROR has no Action to append "-Signed" to, so
//     only a CALL can be signed. Section 7.2 asks for "a signed reply", but
//     gives no format for it.
//   - The header field "OCPPMessageTypedId" contains "the message ID
//     (<MessageTypeId>)". Sign writes the Message Type Number, and
//     ExtractSigned accepts the Message Type Number or the MessageId.
//
// # Connections
//
// The package does not open connections, but it names what Part 4 gives
// the application to open one: [WebSocketSubprotocol], the value of the
// Sec-WebSocket-Protocol header (section 3.1.2), and
// [ChargingStationIdentity], the identity at the end of the connection URL
// (section 3.1.1). [NewChargingStationIdentity] checks it, and
// [ChargingStationIdentity.Equal] compares two identities without regard to
// case. [ComponentOCPPCommCtrlr] and the Key constants, such as
// [KeyWebSocketPingInterval], name the configuration variables of section
// 8.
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
// github.com/aasanchez/ocpp201types.
package ocpp201j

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

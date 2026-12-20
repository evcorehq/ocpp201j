package ocpp201j

// WebSocketSubprotocol is the WebSocket subprotocol name of OCPP 2.0.1. A
// Charging Station "MUST" list the OCPP versions it supports in the
// Sec-WebSocket-Protocol header when it opens the connection, and the CSMS
// gives back the one it accepts:
//
//	Sec-WebSocket-Protocol: ocpp2.0.1
//
// The package does not open connections; the constant is for the WebSocket
// library of the application.
//
// Spec: OCPP 2.0.1 Part 4, section 3.1.2, Table 1; examples in sections
// 3.1.3 and 3.2.
const WebSocketSubprotocol = "ocpp2.0.1"

// ComponentOCPPCommCtrlr is "OCPPCommCtrlr", the component of the
// configuration variables that Part 4 adds "to control JSON/WebSockets
// behaviour" (the Key constants). A CSMS reads and sets them with
// GetVariables and SetVariables, as any other variable.
//
// Spec: OCPP 2.0.1 Part 4, section 8.
const ComponentOCPPCommCtrlr = "OCPPCommCtrlr"

// The variables of the component [ComponentOCPPCommCtrlr] that Part 4,
// section 8 adds. Each one is required, ReadWrite and an integer. The
// package does not check their values; the rules below are for the
// application.
//
// Spec: OCPP 2.0.1 Part 4, sections 8.1 to 8.4.
const (
	// KeyRetryBackOffRepeatTimes is "RetryBackOffRepeatTimes": "When the
	// Charging Station is reconnecting, after a connection loss, it will
	// use this variable for the amount of times it will double the previous
	// back-off time. When the maximum number of increments is reached, the
	// Charging Station keeps connecting with the same back-off time."
	//
	// Spec: section 8.1.
	KeyRetryBackOffRepeatTimes = "RetryBackOffRepeatTimes"
	// KeyRetryBackOffRandomRange is "RetryBackOffRandomRange", in seconds:
	// "the maximum value for the random part of the back-off time".
	//
	// Spec: section 8.2.
	KeyRetryBackOffRandomRange = "RetryBackOffRandomRange"
	// KeyRetryBackOffWaitMinimum is "RetryBackOffWaitMinimum", in seconds:
	// "the minimum back-off time, the first time it tries to reconnect".
	//
	// Spec: section 8.3.
	KeyRetryBackOffWaitMinimum = "RetryBackOffWaitMinimum"
	// KeyWebSocketPingInterval is "WebSocketPingInterval", in seconds: "A
	// value of 0 disables client side websocket Ping / Pong." "Positive
	// values are interpreted as number of seconds between pings. Negative
	// values are not allowed, SetConfiguration is then expected to return a
	// Rejected result."
	//
	// The spec recommends a value smaller than
	// MessageAttemptsTransactionEvent * MessageAttemptIntervalTransactionEvent,
	// so that connectivity issues do not trigger the resend of transaction
	// messages.
	//
	// Spec: section 8.4.
	KeyWebSocketPingInterval = "WebSocketPingInterval"
)

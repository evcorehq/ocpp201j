//go:build !functional && !integration

package ocpp201j_test

// Sample wire messages that the benchmarks share. They follow the message
// structure of OCPP 2.0.1 Part 4, sections 4.2.1 to 4.2.3.
const (
	callMinimal = `[2,"1","Heartbeat",{}]`
	callSmall   = `[2,"19223201","BootNotification",` +
		`{"reason":"PowerUp","chargingStation":` +
		`{"model":"SingleSocketCharger","vendorName":"VendorX"}}]`
	callMedium = `[2,"19223201","TransactionEvent",` +
		`{"eventType":"Started","timestamp":"2026-12-20T12:00:00Z",` +
		`"triggerReason":"Authorized","seqNo":0,` +
		`"transactionInfo":{"transactionId":"tx-42"},` +
		`"idToken":{"idToken":"RFID-ABC123","type":"ISO14443"},` +
		`"evse":{"id":1,"connectorId":1}}]`
	callResultSmall = `[3,"19223201",{"currentTime":` +
		`"2013-02-01T20:53:32.486Z","interval":300,"status":"Accepted"}]`
	callErrorSmall = `[4,"19223201","NotSupported",` +
		`"SetDisplayMessageRequest not implemented",{}]`
	invalidJSON = `not json at all`

	// sampleMessageId is the MessageId of the samples.
	sampleMessageId = "19223201"
	// largeValueLength is the length of the string in the large payload.
	largeValueLength = 4096
)

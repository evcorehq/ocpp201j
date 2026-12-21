//go:build !functional && !integration

package ocpp201j_test

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"encoding/json"
	"fmt"

	"github.com/evcorehq/ocpp201j"
)

// Sign wraps a BootNotification in a signed CALL. The signed message has the
// Action "BootNotification-Signed" and a JWS as its Payload. ExtractSigned
// returns the normal message, and Signature.Verify checks the signature
// with the public key of the signer.
func ExampleSign() {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		fmt.Println(err)

		return
	}

	messageId, err := ocpp201j.NewMessageId("19223201")
	if err != nil {
		fmt.Println(err)

		return
	}

	call, err := ocpp201j.NewCall(
		messageId,
		ocpp201j.ActionBootNotification,
		json.RawMessage(`{"reason":"PowerUp","chargingStation":`+
			`{"model":"SingleSocketCharger","vendorName":"VendorX"}}`),
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	signed, err := ocpp201j.Sign(
		call, ocpp201j.SignatureAlgorithmES256, key, nil,
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println(signed.Action(), signed.Action().IsSigned())

	normal, signature, err := ocpp201j.ExtractSigned(signed)
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println(normal.Action(), string(normal.Payload()))
	fmt.Println(signature.Algorithm(), signature.Verify(&key.PublicKey))

	// Output:
	// BootNotification-Signed true
	// BootNotification {"reason":"PowerUp","chargingStation":{"model":"SingleSocketCharger","vendorName":"VendorX"}}
	// ES256 <nil>
}

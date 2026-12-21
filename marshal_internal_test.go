//go:build !functional && !integration

package ocpp201j

import (
	"encoding/json"
	"errors"
	"testing"
)

func TestMarshalJSON_invalidPayload(t *testing.T) {
	t.Parallel()

	// Only a Call built without NewCall or Parse can hold invalid JSON.
	call := Call{
		messageId: MessageId{value: "1"},
		action:    ActionHeartbeat,
		payload:   json.RawMessage(`{`),
	}

	_, err := call.MarshalJSON()
	if !errors.Is(err, ErrInvalidMessage) {
		t.Fatalf("got %v, want ErrInvalidMessage", err)
	}
}

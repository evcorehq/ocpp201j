//go:build !functional && !integration

package ocpp201j_test

import (
	"testing"

	"github.com/evcorehq/ocpp201j"
)

// TestSpecConstants checks the names of Part 4, sections 3.1.2 and 8.
func TestSpecConstants(t *testing.T) {
	t.Parallel()

	for got, want := range map[string]string{
		ocpp201j.WebSocketSubprotocol:       "ocpp2.0.1",
		ocpp201j.ComponentOCPPCommCtrlr:     "OCPPCommCtrlr",
		ocpp201j.KeyRetryBackOffRepeatTimes: "RetryBackOffRepeatTimes",
		ocpp201j.KeyRetryBackOffRandomRange: "RetryBackOffRandomRange",
		ocpp201j.KeyRetryBackOffWaitMinimum: "RetryBackOffWaitMinimum",
		ocpp201j.KeyWebSocketPingInterval:   "WebSocketPingInterval",
	} {
		if got != want {
			t.Fatalf(errFmtGotWantQ, got, want)
		}
	}
}

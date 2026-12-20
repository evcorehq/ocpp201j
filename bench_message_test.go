//go:build !functional && !integration

package ocpp201j_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/evcorehq/ocpp201j"
)

// benchmarkParse measures Parse on one wire message.
func benchmarkParse(b *testing.B, wire string) {
	b.Helper()
	b.ReportAllocs()

	data := []byte(wire)

	for b.Loop() {
		_, _ = ocpp201j.Parse(data)
	}
}

// benchmarkMarshal measures json.Marshal on one parsed message.
func benchmarkMarshal(b *testing.B, wire string) {
	b.Helper()
	b.ReportAllocs()

	message, parseErr := ocpp201j.Parse([]byte(wire))
	if parseErr != nil {
		b.Fatal(parseErr)
	}

	for b.Loop() {
		_, marshalErr := json.Marshal(message)
		if marshalErr != nil {
			b.Fatal(marshalErr)
		}
	}
}

func BenchmarkParse_CallMinimal(b *testing.B) {
	benchmarkParse(b, callMinimal)
}

func BenchmarkParse_CallSmall(b *testing.B) {
	benchmarkParse(b, callSmall)
}

func BenchmarkParse_CallMedium(b *testing.B) {
	benchmarkParse(b, callMedium)
}

func BenchmarkParse_CallLargePayload(b *testing.B) {
	benchmarkParse(b, `[2,"19223201","DataTransfer",{"vendorId":"`+
		strings.Repeat("x", largeValueLength)+`"}]`)
}

func BenchmarkParse_CallResult(b *testing.B) {
	benchmarkParse(b, callResultSmall)
}

func BenchmarkParse_CallError(b *testing.B) {
	benchmarkParse(b, callErrorSmall)
}

func BenchmarkParse_InvalidJSON(b *testing.B) {
	benchmarkParse(b, invalidJSON)
}

func BenchmarkMarshal_Call(b *testing.B) {
	benchmarkMarshal(b, callSmall)
}

func BenchmarkMarshal_CallResult(b *testing.B) {
	benchmarkMarshal(b, callResultSmall)
}

func BenchmarkMarshal_CallError(b *testing.B) {
	benchmarkMarshal(b, callErrorSmall)
}

func BenchmarkNewMessageId(b *testing.B) {
	b.ReportAllocs()

	for b.Loop() {
		_, err := ocpp201j.NewMessageId(sampleMessageId)
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkParseErrorCode(b *testing.B) {
	b.ReportAllocs()

	for b.Loop() {
		_, err := ocpp201j.ParseErrorCode("NotSupported")
		if err != nil {
			b.Fatal(err)
		}
	}
}

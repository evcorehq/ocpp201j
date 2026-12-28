# ocpp201j

[![CI](https://github.com/evcorehq/ocpp201j/actions/workflows/ci.yml/badge.svg)](https://github.com/evcorehq/ocpp201j/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/evcorehq/ocpp201j.svg)](https://pkg.go.dev/github.com/evcorehq/ocpp201j)
[![Go Report Card](https://goreportcard.com/badge/github.com/evcorehq/ocpp201j)](https://goreportcard.com/report/github.com/evcorehq/ocpp201j)
[![codecov](https://codecov.io/gh/evcorehq/ocpp201j/branch/main/graph/badge.svg)](https://codecov.io/gh/evcorehq/ocpp201j)
[![Go version](https://img.shields.io/github/go-mod/go-version/evcorehq/ocpp201j?logo=go)](#requirements)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

A Go implementation of OCPP-J for OCPP 2.0.1, the JSON over WebSockets
encoding of the Open Charge Point Protocol 2.0.1 (Part 4 of the spec): it
parses, builds and validates the CALL, CALLRESULT and CALLERROR messages
that a Charging Station and a CSMS exchange.

## Overview

`ocpp201j` holds the RPC framework of OCPP 2.0.1 Part 4: the three message
structures, the message type numbers, the message ID, the error codes of a
CALLERROR, and the JSON form of the Payload of each message. It is
transport agnostic: the JSON can come from a WebSocket, a message broker or
a file.

The OCPP 2.0.1 libraries split the spec by part. A rule belongs only to
the library of the part that states it:

| Library | Part of OCPP 2.0.1 |
|---|---|
| [`ocpp201types`](https://github.com/evcorehq/ocpp201types) | Part 2, datatypes, enumerations and primitive types, and their rules |
| [`ocpp201messages`](https://github.com/evcorehq/ocpp201messages) | Part 2, chapter 1, Messages, and the rules of their fields |
| [`ocpp201j`](https://github.com/evcorehq/ocpp201j) | Part 4: JSON over WebSockets, message structures, schemas and CALLERROR |

Every library follows its spec with the published errata. Where the
libraries and the spec disagree, the spec wins: open an issue.

**Status:** stable, v1.2.1. It covers Part 4 of OCPP 2.0.1 and the Payload
of all 128 messages, checked against the official JSON schemas of Part 3.
[CHANGELOG.md](CHANGELOG.md) lists each change.

## Requirements

- Go **1.26** or later (the minimum in `go.mod`; CI runs the tests on the
  latest Go release).

## Installation

```bash
go get github.com/evcorehq/ocpp201j
```

## Versioning

The exported API follows [Semantic Versioning](https://semver.org/). The
module path has no major-version suffix. [CHANGELOG.md](CHANGELOG.md) lists
each change and how to upgrade.

## Usage

The OCPP-J message structures (Part 4, section 4.2):

```text
CALL:       [<MessageTypeId>, "<MessageId>", "<Action>", {<Payload>}]
CALLRESULT: [<MessageTypeId>, "<MessageId>", {<Payload>}]
CALLERROR:  [<MessageTypeId>, "<MessageId>", "<errorCode>",
             "<errorDescription>", {<errorDetails>}]
```

A CALLRESULT does not carry the Action: the receiver knows it from the CALL
with the same MessageId.

### Parse an incoming message

```go
message, err := ocpp201j.Parse(data)
if err != nil {
    // Each broken rule is a *ocpp201j.ValidationError with the element,
    // the spec text of the rule and its section.
    return err
}

switch message := message.(type) {
case ocpp201j.Call:
    fmt.Println(message.MessageId(), message.Action()) // 19223201 BootNotification
case ocpp201j.CallResult:
    // the response to the CALL with the same MessageId
case ocpp201j.CallError:
    fmt.Println(message.ErrorCode(), message.ErrorDescription())
}
```

### Build a CALLERROR

```go
messageId, err := ocpp201j.NewMessageId("162376037")
if err != nil {
    return err
}

callError, err := ocpp201j.NewCallError(
    messageId,
    ocpp201j.ErrorCodeNotSupported,
    "SetDisplayMessageRequest not supported",
    json.RawMessage(`{}`),
)
if err != nil {
    return err
}

data, err := json.Marshal(callError)
// [4,"162376037","NotSupported","SetDisplayMessageRequest not supported",{}]
```

### Decode and encode a Payload

```go
call := message.(ocpp201j.Call)
if call.Action() == ocpp201j.ActionBootNotification {
    request, err := ocpp201j.DecodeRequest[bootnotification.Request](
        call.Payload(),
    )
    if err != nil {
        // Each fault is a *ocpp201j.PayloadError with the field, the
        // ErrorCode of Table 8 to answer with, the rule and its section.
        return err
    }

    fmt.Println(request.Reason()) // PowerUp
}

payload, err := ocpp201j.EncodeResponse(response) // a bootnotification.Response
if err != nil {
    return err
}

result, err := ocpp201j.NewCallResult(call.MessageId(), payload)
```

`DecodeRequest` and `EncodeRequest` take the Request of an Action, and
`DecodeResponse` and `EncodeResponse` its Response, as the packages of
[`ocpp201messages`](https://github.com/evcorehq/ocpp201messages) define
them. The compiler rejects any other type.

### Sign and verify a message

```go
// key is a crypto.Signer: a P-256 ECDSA key for ES256, or an RSA key of
// 2048 bits or more for RS256 and RS384 (section 7.3). certificate holds
// its public key and gives the "x5t#S256" header (section 7.4); nil
// leaves it out.
signed, err := ocpp201j.Sign(call, ocpp201j.SignatureAlgorithmES256, key, certificate)
if err != nil {
    return err
}
// [2,"19223201","BootNotification-Signed",{"protected":"...","payload":"...","signature":"..."}]

// On receipt: call.Action().IsSigned() tells a signed CALL apart.
normal, signature, err := ocpp201j.ExtractSigned(call)
if err != nil {
    return err
}
// Section 7.2: checking the signature is optional.
if err := signature.Verify(publicKey); err != nil {
    // errors.Is(err, ocpp201j.ErrInvalidSignature)
}
```

Section 7 leaves three points open. The signed message keeps the 4 elements
of section 4.2.1 (no `{<Extension>}` element). Only a `CALL` can be signed,
because a `CALLRESULT` or `CALLERROR` has no Action to append "-Signed" to.
The header field keeps the spelling `OCPPMessageTypedId` of section 7.1:
`Sign` writes the Message Type Number, and `ExtractSigned` accepts the
Message Type Number or the MessageId. The package doc lists the details.

### Connect a Charging Station

The connection URL ends with the Charging Station identity, percent-encoded
(section 3.1.1). Decode it and build a `ChargingStationIdentity`, which
checks the identifierString character set, the ban on ":" and the maximum of
48 characters. `Equal` ignores case, because identifierString is
case-insensitive. Accept the subprotocol `WebSocketSubprotocol`
(section 3.1.2):

```go
segment, err := url.PathUnescape(path.Base(request.URL.EscapedPath()))
identity, err := ocpp201j.NewChargingStationIdentity(segment)
// errors.Is(err, ocpp201j.ErrInvalidChargingStationIdentity)

// Sec-WebSocket-Protocol: ocpp2.0.1
protocol := ocpp201j.WebSocketSubprotocol
```

`ComponentOCPPCommCtrlr` and the `Key` constants name the variables of
section 8, such as `KeyWebSocketPingInterval`.

### Error handling

Every rule that a message breaks is a `*ocpp201j.ValidationError` with the
element (`Field`), the exact spec text (`Rule`) and the Part 4 section
(`Section`). `Parse` and the constructors wrap one of two sentinel errors:

```go
_, err := ocpp201j.Parse(data)
switch {
case errors.Is(err, ocpp201j.ErrUnsupportedMessageType):
    // the Message Type Number is not 2, 3 or 4: ignore the whole message
    // (section 4.1.3, errata 2026-09 item 4.1)
case errors.Is(err, ocpp201j.ErrInvalidMessage):
    // the message breaks another rule of section 4
}
```

`Error()` never prints the rejected value, only its length; read the `Value`
field where your application decides it is safe.

The godoc on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp201j)
lists every function, type and error, with runnable examples.

## Design Principles

1. **Spec first** - Every rule cites its section, table or errata item of
   Part 4
2. **Spec terms** - Go names follow the words of Part 4, section 4
3. **First-class types** - A spec concept with a rule is its own type
4. **Minimal API** - Only what the spec needs is exported
5. **No Panics** - Library never panics, logs or exits; all errors returned
6. **No workflow** - Connections, timeouts and request matching belong to the
   application

## Spec Coverage

| OCPP 2.0.1 Part 4 | Status |
|---|---|
| 4.1 A message is a JSON array (the wrapper) | Checked by `Parse` |
| 4.1.2 Valid JSON encoded with UTF-8 | Checked by `Parse` and the constructors |
| 4.1.3 Message Type Numbers 2, 3 and 4 (Table 3); ignore any other (errata 2026-09, item 4.1) | Checked by `Parse` (`ErrUnsupportedMessageType`) |
| 4.1.4 Message ID: string[36] (Table 4) | Checked by `Parse` and `NewMessageId` |
| 4.1.4 Message ID unique per sender, equal in the response | Not checked: needs the history of the sender |
| 4.1.5 Payload a JSON object, or null when there is no payload | Checked by `Parse`, `NewCall` and `NewCallResult` |
| 4.1.6, 4.2.1 CALL: 4 elements, Action a case-sensitive string (Table 5) | Checked by `Parse` and `NewCall`; `Action.IsValid` for the 64 messages |
| 4.2.2 CALLRESULT: 3 elements (Table 6) | Checked by `Parse` and `NewCallResult` |
| 4.2.3 CALLERROR: 5 elements, ErrorCode of Table 8, errorDescription string[255], errorDetails a JSON object (Table 7) | Checked by `Parse` and `NewCallError` |
| 4.3 Table 8, MessageTypeNotSupported deprecated (errata 2026-09, item 4.2) | `ErrorCode`, `ErrorCodeMessageTypeNotSupported` marked Deprecated |
| 4.1.5 Optional field left out, never null, {} or [] | Checked by `DecodeRequest` and `DecodeResponse` (TypeConstraintViolation); the encoders leave it out |
| 9 additionalProperties false; customData allows any other property | Checked by `DecodeRequest` and `DecodeResponse` (ProtocolError) |
| Part 3 JSON schemas: required fields, JSON types, cardinality | Checked by `DecodeRequest` and `DecodeResponse` |
| 3.1.1 Charging Station identity: identifierString, no ":", at most 48 characters | Checked by `NewChargingStationIdentity`; `Equal` ignores case |
| 3.1.2 WebSocket subprotocol ocpp2.0.1 (Table 1) | `WebSocketSubprotocol` |
| 8 Configuration variables of OCPPCommCtrlr | `ComponentOCPPCommCtrlr` and the `Key` constants; values not checked |
| 7 Signed messages: `<Action>-Signed`, Flattened JWS, ES256/RS256/RS384, x5t#S256 | `Sign`, `ExtractSigned`, `Signature.Verify` (CALL only: the spec gives no format for a signed CALLRESULT) |

## Development

### Commands

The `Makefile` is the same in every OCPP library of the project.
[AGENTS.md](AGENTS.md) lists the tools that each target needs.

```bash
make test               # Coverage run of every level, then the fuzzers
make check              # Lint, unit and functional tests, build: what CI checks
make test-unit          # Unit tests only (*_test.go)
make test-functional    # Functional tests only (*_functional_test.go)
make test-race          # Every level with the race detector
make test-coverage      # Every level under -race, each package held to its floor
make test-coverage-html # HTML coverage report, in reports/coverage.html
make test-example       # Example tests (the godoc examples)
make test-fuzz          # Each fuzz target for FUZZ_TIME (default 5s)
make test-bench         # Benchmarks, in reports/bench.txt
make lint               # golangci-lint, go vet (also GOARCH=386), test levels
make lint-md            # markdownlint on every Markdown file
make format             # gci, gofumpt, golines and gofmt
make api-diff           # Exported API changes compared with origin/main
make release-check      # Exported API changes since the latest release
make pkgsite            # Local documentation server on port 8080
```

### Tests

[docs/testing.md](docs/testing.md) is the testing policy: the test levels,
what a change owes, and how to run each level. The test level of a file
comes from its name and its build constraint:

- Unit tests: `*_test.go`, with `//go:build !functional && !integration`.
  Runnable examples, race tests, benchmarks and most fuzz targets are unit
  tests.
- Functional tests: `*_functional_test.go`, with
  `//go:build !unit && !integration`. Here they read the schemas, sample
  payloads and fuzz seeds in `testdata/`, or use fake signers.

Fuzz targets and benchmarks sit beside the code they test. Plain
`go test ./...` runs every level, and each fuzz target over its seeds and
over the crashers saved in `testdata/fuzz/`. `make test-fuzz` fuzzes each
target for `FUZZ_TIME`; `make test-bench` runs the benchmarks.

CI runs every level once under the race detector, holds each package to
90% statement coverage, and checks the level of each test file. The
Weekly workflow fuzzes and benchmarks.

### CI

GitHub Actions runs the same workflows as in the other OCPP libraries: CI
(module hygiene, every test level under the race detector with a 90%
coverage floor, golangci-lint v2.15.0, go vet also with `GOARCH=386` and the
test-levels check, docs smoke with markdownlint, API diff, required
checks), Dependency Review, Weekly Security, Weekly, Go Report Card and
Release.

### Project Structure

```text
.
├── *.go               # The package: Parse, Call, CallResult, CallError,
│                      # MessageType, MessageId, Action, ErrorCode, errors,
│                      # ChargingStationIdentity, spec constants,
│                      # signed messages (Sign, ExtractSigned, Signature)
├── codec*.go          # DecodeRequest, DecodeResponse, EncodeRequest,
│                      # EncodeResponse
├── decode.go          # Reads JSON fields, maps faults to Table 8
├── encode.go          # Writes JSON fields
├── payload*.go        # One file per message
├── classes_*.go       # The classes of Part 2, by message group
├── *_test.go          # Tests beside the code (docs/testing.md)
├── example_*_test.go  # Runnable examples shown on pkg.go.dev
├── testdata/          # The 128 JSON schemas of Part 3, a payload with
│                      # every field and one with the required fields
│                      # only for each message, and the fuzz seeds
├── docs/testing.md    # Testing policy
└── scripts/           # Release and CI helper scripts
```

## Documentation

The godoc is the main documentation. Read it on
[pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp201j), or run a local
pkgsite server with `make pkgsite` and open
`http://localhost:8080/github.com/evcorehq/ocpp201j`.

Other sources:

- [OCPP 2.0.1 specification](https://openchargealliance.org/protocols/open-charge-point-protocol/)
- [OCPP 2.0.1 as Markdown](https://github.com/aasanchez/ocpp.md), the spec
  source of this project
- [`ocpp201messages`
  documentation](https://pkg.go.dev/github.com/evcorehq/ocpp201messages)
- [`ocpp201types`
  documentation](https://pkg.go.dev/github.com/evcorehq/ocpp201types)

## Security

Report a vulnerability in private, with [GitHub private vulnerability
reporting](https://github.com/evcorehq/ocpp201j/security). Do not open a
public issue for it.

The package never panics, logs or exits: a function reports each rule that
the input breaks as an error, and your application decides what to do.

## Contributing

Read [CONTRIBUTING.md](CONTRIBUTING.md) before you open a pull request.
[AGENTS.md](AGENTS.md) lists the tools, the commands and the rules of the
project, for people and coding agents.

## Changelog

[CHANGELOG.md](CHANGELOG.md) lists the changes in each release, with the
breaking changes and how to upgrade.

## License

[MIT](LICENSE). Copyright (c) 2026 Alexis Sánchez.

Contributions are accepted under the
[Contributor License Agreement](CLA.md).

# Changelog

All notable changes to this project are listed in this file.

The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
with the section names of Conventional Changelog. The project follows
[Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Bug Fixes

- `DecodePayload` accepts a zero with a large exponent, such as `0e500`, as 0 in
  a field of the type decimal (section 2.1.4). Before, it refused it.
  ([#44](https://github.com/evcorehq/ocpp201j/pull/44))
- `Sign` refuses an Action that is empty or only "-Signed" (section 7.1). Before,
  it returned a message that `ExtractSigned` refuses.
  ([#44](https://github.com/evcorehq/ocpp201j/pull/44))
- `Sign` returns an error that wraps `ErrInvalidSignature` when the signer
  returns an R or S that does not fit ES256 (RFC 7518, section 3.4). Before, it
  panicked, or signed with a wrong value.
  ([#44](https://github.com/evcorehq/ocpp201j/pull/44))

## [1.2.3] - 2026-12-31

### Bug Fixes

- `ExtractSigned` checks the member `header`, the JWS Unprotected Header. It
  refuses one that is empty or no JSON object, `crit`, and a name that is also
  in the JWS Protected Header (section 7.1; RFC 7515, sections 4.1.11 and
  7.2.1). Before, it did not look at the member.
  ([#42](https://github.com/evcorehq/ocpp201j/pull/42))
- `ExtractSigned` refuses an Action with "-Signed" twice: the part before it is
  not the Action of a normal message (section 7.1).
  ([#42](https://github.com/evcorehq/ocpp201j/pull/42))
- `Parse` checks half of a surrogate pair, such as `"\ud83d"`, for each element.
  The error of a Payload names the MessageType and the `MessageId` again, so the
  application can answer the message. Before, it could not (section 4.1.2).
  ([#38](https://github.com/evcorehq/ocpp201j/pull/38))
- `ExtractSigned` refuses a `<SignedPayload>` with a line break in a base64url
  text, or with a JWS Protected Header that is not UTF-8 (section 7.1; RFC 7515,
  section 5.2).
  ([#38](https://github.com/evcorehq/ocpp201j/pull/38))
- `Sign` and `Signature.Verify` return an error for an EC key with no point.
  They did panic.
  ([#38](https://github.com/evcorehq/ocpp201j/pull/38))
- `ExtractSigned` refuses a `<SignedPayload>` whose `protected`, `payload` or
  `signature` is `null` (section 7.1; RFC 7515, section 7.2.1).
  Before, it read `null` as empty text.
  ([#39](https://github.com/evcorehq/ocpp201j/pull/39))
- `DecodeRequest` refuses a PublishFirmwareStatusNotificationRequest with status
  Published and no location: "Required if status is Published" (Part 2,
  Messages, section 1.42.1). The rule is the one of `ocpp201messages` v1.1.3.
  ([#43](https://github.com/evcorehq/ocpp201j/pull/43))
- `DecodeRequest` and `DecodeResponse` accept a dateTime with a leap second,
  such as `2016-12-31T23:59:60Z` (RFC 3339, section 5.7). The rule is the one of
  `ocpp201types` v1.2.2.
  ([#43](https://github.com/evcorehq/ocpp201j/pull/43))

### Build System

- Each pull request runs the strictness suite of `ocpp-conformance`: rules of the
  OCPP spec against the real engine, built with the change. `AGENTS.md` says what
  to do when a rule fails.
- CI keeps the Go modules and the compiled code between runs, and skips its jobs
  on `main` when a pull request passed with the same files.
- `govulncheck` runs in the Test job of a pull request. The Security workflow
  runs every Sunday only.
- `scripts/release.sh` does not fuzz again: Full tests did it for the same files.
- By default, `make test-fuzz` runs each target for a number of inputs, not for
  a time. With a time, Go can fail when no input failed.

## [1.2.2] - 2026-12-30

### Bug Fixes

- The error of `DecodeRequest` and `DecodeResponse` joins at most 100 faults,
  and `Parse` keeps no more elements than a message can have. One frame of 1 MiB
  could take hundreds of MiB of memory.
- Half of a surrogate pair, such as `"\ud800"`, is not valid JSON text. It was
  read as U+FFFD, so the answer to a CALL had another MessageId (section 4.1.4).
- `EncodeRequest` and `EncodeResponse` leave out an optional field without a
  value: `data` that is `null`, `{}` or `[]`, and an empty `modem`,
  `unitOfMeasure` or `chargingProfileCriteria` (section 4.1.5).
- `EncodeRequest` and `EncodeResponse` refuse data and customData that are not
  UTF-8 (section 4.1.2), and the error names the field.
- `Sign` and `Signature.Verify` return an error for a nil key pointer. They
  panicked.
- An integer with a huge exponent, such as `1e9223372036854775807`, is out of
  range. It made `DecodeRequest` and `DecodeResponse` panic.

### Documentation

- `CONTRIBUTING.md` says when the module path needs the major version, such as
  `/v2`.

### Build System

- `scripts/release.sh` stops when the Full tests workflow did not pass for the
  files that it releases.
- The workflow Weekly is now Full tests, and Weekly Security is now Security.
- `make test-fuzz` fails when a package does not compile. Before, it left out the
  fuzz targets of that package and passed.
- CI also shows the compile errors of `go vet` at their line in the pull request.
- CI shows the last diagnostic of a tool also when its output has no line break
  at the end.
- Use the main commit of `ocpp201messages`.
- `scripts/release.sh` also stops for an untracked file, and removes the local
  tag when a hook or a rule declines it at every push address of origin, so the
  release can run again.
- `make api-diff`, the check for a breaking change in CI and the annotations of
  CI handle a base without a `go.mod`, a long list of commits and a file name
  with a comma.

## [1.2.1] - 2026-12-28

### Documentation

- The package has a runnable example that answers a message: it reads the
  JSON text, checks the payload, builds the answer and writes it.

### Build System

- A release tag must have a signature of the maintainer again.
- `scripts/annotate-go-diagnostics.sh` also works with bash 3.2, the version of
  macOS. Its tests failed there, so `scripts/release.sh` stopped before the tag.
- Dependabot looks for new versions on the first day of every other month, at
  00:00 UTC, and no longer every Monday.

## [1.2.0] - 2026-12-26

This release tells the application which message a fault belongs to.

### Features

- `ValidationError` has the new fields `MessageType` and `MessageId`: the
  type and the message ID of the message that `Parse` rejected, so that the
  application can answer a CALL that has a fault with a CALLERROR.

### Build System

- A release tag needs no signature for now.
- Add bats tests of the release scripts (`scripts/*.bats`, from the shared
  template), the `make test-scripts` target and the CI job "Script tests",
  which the required checks now include.

### Tests

- Adopt the testing policy in [docs/testing.md](docs/testing.md): each test
  file has one level (unit or functional) set by its name and build
  constraint. The tests of `tests/`, `tests_fuzz/`, `tests_benchmark/` and
  `tests_race/` move beside the code, without build tags, so plain
  `go test ./...` runs every level, every fuzz seed and the race tests. CI
  runs every level under `-race`, holds the package to 90% coverage and
  checks the level of each test file. New `make` targets: `check`,
  `test-unit`, `test-functional`, `test-integration`, `test-coverage-html`,
  `lint-levels`. `make test-all` is gone; `make test` replaces it. No API
  change. ([#16])

## [1.1.0] - 2026-12-20

This release follows `ocpp201messages` and `ocpp201types` to their new module
paths in the `evcorehq` GitHub organization. The names and the behavior of the
API do not change, but the API now uses the message and type packages from their
new paths.

### Build System

- Require `github.com/evcorehq/ocpp201messages` v1.1.0 and
  `github.com/evcorehq/ocpp201types` v1.2.0, the first releases at their new
  paths. They were `github.com/aasanchez/ocpp201messages` and
  `github.com/aasanchez/ocpp201types`. Code that uses this module with the types
  of those modules must import the new paths. ([#15])

## [1.0.0] - 2026-12-20

The first stable release. It holds the RPC framework of OCPP 2.0.1
Edition 4, Part 4, with the errata sheet 2026-09, and the JSON form of the
Payload of all 128 messages of Part 2, built on `ocpp201messages` v1.0.0
and `ocpp201types` v1.1.0. Tests check every payload codec against the
official JSON schemas of Part 3, and fuzz, race and benchmark suites cover
the parser and the codec. Signed messages (Part 4, section 7) sign and
verify a CALL with ES256, RS256 or RS384, using only the Go standard
library.

### Features

- Add the RPC framework of Part 4, section 4: `Parse`, `Call`,
  `CallResult`, `CallError` with `NewCall`, `NewCallResult` and
  `NewCallError`, `MessageType` (Table 3), `MessageId` (Table 4), `Action`
  with the 64 messages of OCPP 2.0.1 (Table 5), `ErrorCode` with the 12
  codes of Table 8 and `ParseErrorCode`, and the errors
  `ValidationError`, `ErrInvalidMessage` and `ErrUnsupportedMessageType`.
  Parse checks UTF-8 (section 4.1.2), a Payload that is an object or null
  (section 4.1.5), an errorDescription of at most 255 characters and an
  errorDetails object (Table 7). An unknown Message Type Number wraps
  `ErrUnsupportedMessageType`, so the application ignores the message
  (errata 2026-09, item 4.1). `ErrorCodeMessageTypeNotSupported` is
  deprecated (errata 2026-09, item 4.2). ([#2])
- Add the payload codec: `DecodeRequest`, `DecodeResponse`,
  `EncodeRequest` and `EncodeResponse`, with the constraints
  `RequestPayload` and `ResponsePayload`, and `PayloadError`, which names
  the ErrorCode of Table 8 for each fault. Decoding checks the JSON schemas
  of Part 3 (required fields, JSON types and cardinality), rejects a field
  that the schema does not define outside customData (section 9) and an
  optional field that is null, {} or [] (section 4.1.5), then builds the
  message with the constructors of ocpp201messages. This change covers the
  core messages: Authorize, BootNotification, ClearCache, DataTransfer,
  GetLocalListVersion, Heartbeat, SendLocalList and StatusNotification.
  ([#3])
- Add the payload codec of the provisioning messages:
  ClearVariableMonitoring, CustomerInformation, GetBaseReport, GetLog,
  GetMonitoringReport, GetReport, GetVariables, LogStatusNotification,
  NotifyCustomerInformation, NotifyEvent, NotifyMonitoringReport,
  NotifyReport, Reset, SetMonitoringBase, SetMonitoringLevel,
  SetNetworkProfile, SetVariableMonitoring and SetVariables. It adds the
  field types boolean and decimal: a decimal with an exponent, such as
  1.5e1, is read in decimal notation. ([#4])
- Add the payload codec of the security messages: CertificateSigned,
  DeleteCertificate, Get15118EVCertificate, GetCertificateStatus,
  GetInstalledCertificateIds, InstallCertificate, SecurityEventNotification
  and SignCertificate. ([#5])
- Add the payload codec of the transaction messages: CancelReservation,
  ChangeAvailability, CostUpdated, GetTransactionStatus, MeterValues,
  RequestStartTransaction, RequestStopTransaction, ReservationStatusUpdate,
  ReserveNow, TransactionEvent, TriggerMessage and UnlockConnector. ([#6])
- Add the payload codec of the smart charging messages:
  ClearChargingProfile, ClearedChargingLimit, GetChargingProfiles,
  GetCompositeSchedule, NotifyChargingLimit, NotifyEVChargingNeeds,
  NotifyEVChargingSchedule, ReportChargingProfiles and SetChargingProfile.
  ([#7])
- Add the payload codec of the firmware and display messages:
  ClearDisplayMessage, FirmwareStatusNotification, GetDisplayMessages,
  NotifyDisplayMessages, PublishFirmware, PublishFirmwareStatusNotification,
  SetDisplayMessage, UnpublishFirmware and UpdateFirmware. ([#8])
- Add the names and the identity of a connection: `WebSocketSubprotocol`
  ("ocpp2.0.1", section 3.1.2), `ComponentOCPPCommCtrlr` and the variables
  `KeyRetryBackOffRepeatTimes`, `KeyRetryBackOffRandomRange`,
  `KeyRetryBackOffWaitMinimum` and `KeyWebSocketPingInterval` (section 8),
  and `ChargingStationIdentity` with `NewChargingStationIdentity`, `Equal`
  and the error `ErrInvalidChargingStationIdentity` (section 3.1.1:
  identifierString without ":", at most 48 characters). ([#11])
- Add signed messages (section 7): `Sign` wraps a `Call` in a signed
  message with the Action `<Action>-Signed` and a Flattened JWS JSON
  Serialization as its Payload, signed with ES256, RS256 or RS384
  (`SignatureAlgorithm`, section 7.3) and with the optional `x5t#S256`
  header (section 7.4). `ExtractSigned` returns the encapsulated Call and
  its `Signature`, and `Signature.Verify` checks it; a bad signature wraps
  `ErrInvalidSignature`. `Action.IsSigned` reports a signed Action. Only a
  CALL can be signed, because the spec gives no format for a signed
  CALLRESULT. ([#13])

### Tests

- Add the schema conformance tests: a copy of the 128 JSON schemas of
  Part 3 in `tests/testdata/schemas`, and a test that checks each codec
  against its schema, one field at a time (missing required field,
  undefined field, empty optional field, wrong JSON type, maxLength, enum,
  date-time, integer fraction, minimum and maximum, and maxItems). ([#9])
- Add the opt-in suites: fuzzers for `Parse`, `NewMessageId`,
  `ParseErrorCode` and the 128 payloads (`./tests_fuzz`), race tests for
  `Parse`, the constructors and the payload codec (`./tests_race`), and
  benchmarks for parsing, marshaling, decoding and encoding
  (`./tests_benchmark`). ([#10])

### Build System

- Add the Go module `github.com/evcorehq/ocpp201j`, with the Makefile, lint
  configuration, CI, Weekly, Security and Release workflows and release
  scripts shared with the other OCPP libraries. ([#1])

[Unreleased]: https://github.com/evcorehq/ocpp201j/compare/v1.2.3...HEAD
[1.2.3]: https://github.com/evcorehq/ocpp201j/compare/v1.2.2...v1.2.3
[1.2.2]: https://github.com/evcorehq/ocpp201j/compare/v1.2.1...v1.2.2
[1.2.1]: https://github.com/evcorehq/ocpp201j/compare/v1.2.0...v1.2.1
[1.2.0]: https://github.com/evcorehq/ocpp201j/compare/v1.1.0...v1.2.0
[1.1.0]: https://github.com/evcorehq/ocpp201j/compare/v1.0.0...v1.1.0
[1.0.0]: https://github.com/evcorehq/ocpp201j/releases/tag/v1.0.0
[#1]: https://github.com/evcorehq/ocpp201j/pull/1
[#2]: https://github.com/evcorehq/ocpp201j/pull/2
[#3]: https://github.com/evcorehq/ocpp201j/pull/3
[#4]: https://github.com/evcorehq/ocpp201j/pull/4
[#5]: https://github.com/evcorehq/ocpp201j/pull/5
[#6]: https://github.com/evcorehq/ocpp201j/pull/6
[#7]: https://github.com/evcorehq/ocpp201j/pull/7
[#8]: https://github.com/evcorehq/ocpp201j/pull/8
[#9]: https://github.com/evcorehq/ocpp201j/pull/9
[#10]: https://github.com/evcorehq/ocpp201j/pull/10
[#11]: https://github.com/evcorehq/ocpp201j/pull/11
[#13]: https://github.com/evcorehq/ocpp201j/pull/13
[#15]: https://github.com/evcorehq/ocpp201j/pull/15
[#16]: https://github.com/evcorehq/ocpp201j/pull/16

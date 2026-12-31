# AGENTS.md

This file is for people and coding agents who change `ocpp201j`. It lists the
tools you need, the commands to run and the rules of the project.
[CONTRIBUTING.md](CONTRIBUTING.md) explains the rules and the pull request
process.

## What this package is

`ocpp201j` holds OCPP-J for OCPP 2.0.1: Part 4 of the spec, "JSON over
WebSockets implementation guide". That is the RPC framework of section 4
(the `Call`, `CallResult` and `CallError` message structures, the message
type numbers, the message ID and the error codes of Table 8), the JSON form
of the payloads, the constants of sections 3 and 8, and the errata 2026-09
items for Part 4. It holds nothing else:

- The datatypes, enumerations and primitive types of Part 2, such as
  `String20`, `IdTokenType` and `ChargingProfileType`, and their rules
  belong to [`ocpp201types`](https://github.com/evcorehq/ocpp201types).
- The messages of Part 2, chapter 1 (Messages) and the rules of their
  fields belong to
  [`ocpp201messages`](https://github.com/evcorehq/ocpp201messages).
- WebSocket connections, compression, timeouts, matching a `CallResult` to
  its `Call`, routing through a Local Controller and every other piece of
  workflow belong to the application.
- Signed messages (section 7) are optional and not part of this package.

Do not check a rule of Part 2 again here. The payload codec reads JSON into
the types of `ocpp201messages` and `ocpp201types` through their
constructors, and maps their errors to the ErrorCode of Table 8.

## Terminology

The code uses the words of OCPP 2.0.1 Part 4, section 4. Reading the code
should feel like reading the spec.

| Spec term | Meaning |
| --- | --- |
| Message | The JSON array (not "frame") |
| MessageTypeId, Message Type Number | The integer 2, 3 or 4 (Table 3) |
| MessageId | The string that matches a response to its request; at most 36 characters (Table 4) |
| Action | The case-sensitive message name without the "Request" suffix (section 4.1.6, Table 5) |
| Payload | The JSON object with the fields of the message; `{}` when there is no payload (section 4.1.5) |
| CALL, CALLRESULT, CALLERROR | Message types 2, 3 and 4 (`Call`, `CallResult`, `CallError` in Go) |
| Request, Response | The two parts of a message: the Payload of a CALL and of its CALLRESULT. The types are those of `ocpp201messages` |
| ErrorCode | A code of Table 8 |
| ErrorDescription | string[255]: "Should be filled in if possible, otherwise a clear empty string" (Table 7) |
| ErrorDetails | A JSON object; `{}` when there are no details (Table 7) |
| Charging Station, CSMS | The two OCPP actors |

## Prerequisites

- Go 1.26 or later (the minimum in `go.mod`).
- `make` and `git`.
- For `make lint`: [golangci-lint](https://golangci-lint.run/) v2.15.0, the
  version CI pins. It runs staticcheck, so staticcheck needs no install of
  its own.
- For `make lint-md`: [Node.js](https://nodejs.org/), for `npx`. The target
  runs markdownlint-cli at the version that CI pins.
- For `make format`: [gci](https://github.com/daixiang0/gci),
  [gofumpt](https://github.com/mvdan/gofumpt),
  [golines](https://github.com/segmentio/golines) and
  [ripgrep](https://github.com/BurntSushi/ripgrep) (`rg`).

`make api-diff` and `make release-check` download their tools with `go run`.

## Commands

The `Makefile` is the same in every OCPP library of the project.

| Command | What it does |
| --- | --- |
| `make test` | Coverage run of every level, then the fuzzers |
| `make check` | Lint, unit and functional tests, and build: what CI checks |
| `make test-unit` | Unit tests only (`*_test.go`, `-tags=unit`) |
| `make test-functional` | Functional tests only (`*_functional_test.go`, `-tags=functional`) |
| `make test-race` | Every level with the race detector |
| `make test-coverage` | Every level under `-race`, each package held to its floor (90%) |
| `make test-example` | The `Example` functions |
| `make test-fuzz` | Each fuzz target for `FUZZ_TIME` (default `100000x`, inputs) |
| `make test-bench` | Benchmarks, saved to `reports/bench.txt` |
| `make test-scripts` | The bats tests of the shell scripts (`scripts/*.bats`). Needs bats 1.13.0 |
| `make lint` | golangci-lint, go vet (also with `GOARCH=386`) and the test-levels check. It fails on any finding |
| `make lint-levels` | The test-levels check alone (docs/testing.md section 4) |
| `make lint-md` | markdownlint on every Markdown file, with `.markdownlint.json`. It fails on any finding |
| `make format` | Format the code |
| `make api-diff` | Exported API changes compared with `origin/main` |
| `make release-check` | Exported API changes since the latest release, and the suggested next version |

## Rules

- **Stable rules are locked.** The check "Engine / Strictness" runs the rules of
  the OCPP spec in `strict/` of `ocpp-conformance` against the engine with this
  change. When a rule fails, correct the code. Never edit, skip or delete a
  stable rule, never change `strict/stable.lock`, and never run
  `scripts/strict.sh sign` or `remove`. If the rule looks wrong, stop and show
  the maintainer the text of the spec
  ([strict.md](https://github.com/evcorehq/ocpp-conformance/blob/main/docs/strict.md)).
- **Spec first.** Every rule cites its section, table or errata item of
  OCPP 2.0.1 Part 4. When the code and the spec differ, the spec wins. The
  spec source is the repository `aasanchez/ocpp.md`: Part 4 in
  `OCPP201.md` (with the errata 2026-09 items as notes) and the JSON
  schemas of Part 3 in `spec.d/2.0.1/OCPP-2.0.1_part3_JSON_schemas`. A copy
  of the schemas is in `testdata/schemas`; the schema conformance
  test checks every payload codec against them. When the schemas change in
  `ocpp.md`, copy them again.
- **First-class types.** A spec concept with a rule is its own Go type with
  a validating constructor, not a bare `string` or `int`.
- **Minimal API.** Export only what the spec needs. Weigh every new exported
  name.
- **Report, do not decide.** Functions return errors. The package never
  panics, logs or exits.
- **Definition of done.** A change updates the tests, examples, godoc,
  doc.go, README and, for an API or rule change, a line under `Unreleased` in
  CHANGELOG.md, in the same pull request.
- **Branches** follow [Conventional Branch](https://conventionalbranch.org/):
  `feature/`, `bugfix/`, `hotfix/`, `release/` or `chore/`, then a short
  description in lower case with hyphens.
- **No AI attribution** in commits, pull requests, issues, reviews or code
  comments.
- **Plain language** (ISO 24495-1) in docs, godoc and error text.

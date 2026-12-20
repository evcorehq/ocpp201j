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
| [`ocpp201types`](https://github.com/aasanchez/ocpp201types) | Part 2, datatypes, enumerations and primitive types, and their rules |
| [`ocpp201messages`](https://github.com/aasanchez/ocpp201messages) | Part 2, chapter 1, Messages, and the rules of their fields |
| [`ocpp201j`](https://github.com/evcorehq/ocpp201j) | Part 4: JSON over WebSockets, message structures, schemas and CALLERROR |

Every library follows its spec with the published errata. Where the
libraries and the spec disagree, the spec wins: open an issue.

**Status:** in development. [CHANGELOG.md](CHANGELOG.md) lists each change.

## Requirements

- Go **1.26** or later (the minimum in `go.mod`; CI also tests the latest
  Go release).

## Installation

```bash
go get github.com/evcorehq/ocpp201j
```

## Versioning

The exported API follows [Semantic Versioning](https://semver.org/). The
module path has no major-version suffix. [CHANGELOG.md](CHANGELOG.md) lists
each change and how to upgrade.

## Design Principles

1. **Spec first** - Every rule cites its section, table or errata item of
   Part 4
2. **Spec terms** - Go names follow the words of Part 4, section 4
3. **First-class types** - A spec concept with a rule is its own type
4. **Minimal API** - Only what the spec needs is exported
5. **No Panics** - Library never panics, logs or exits; all errors returned
6. **No workflow** - Connections, timeouts and request matching belong to the
   application

## Development

### Commands

The `Makefile` is the same in every OCPP library of the project.
[AGENTS.md](AGENTS.md) lists the tools that each target needs.

```bash
make test           # Unit tests with coverage, in reports/coverage.out
make test-coverage  # HTML coverage report, in reports/coverage.html
make test-example   # Example tests (the godoc examples)
make test-race      # All tests with the race detector
make test-fuzz      # Each fuzzer in ./tests_fuzz for FUZZTIME (default 5s)
make test-bench     # Benchmarks in ./tests_benchmark, in reports/bench.txt
make test-all       # lint, test, test-example, test-fuzz, test-bench, test-race
make lint           # golangci-lint and go vet, also with GOARCH=386
make lint-md        # markdownlint on every Markdown file
make format         # gci, gofumpt, golines and gofmt
make api-diff       # Exported API changes compared with origin/main
make release-check  # Exported API changes since the latest release
make pkgsite        # Local documentation server on port 8080
```

### CI

GitHub Actions runs the same workflows as in the other OCPP libraries: CI
(module hygiene, tests with coverage, race, golangci-lint v2.15.0, go vet
also with `GOARCH=386`, docs smoke with markdownlint, API diff, required
checks), Dependency Review, Weekly Security, Weekly, Go Report Card and
Release.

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
  documentation](https://pkg.go.dev/github.com/aasanchez/ocpp201messages)
- [`ocpp201types`
  documentation](https://pkg.go.dev/github.com/aasanchez/ocpp201types)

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

# Contributing

Thanks for your interest in improving `ocpp201j`.

## Quick start

- Install the prerequisites listed in `AGENTS.md`.
- Run formatting and quality checks before opening a PR:
  - `make format`
  - `make lint`
  - `make lint-md` (when you change a Markdown file)
  - `make test`

### Lint configuration

`golangci.yml` is shared with the other OCPP libraries (`ocpp16types`,
`ocpp16messages`, `ocpp16j`, `ocpp201types`, `ocpp201messages`, `ocpp21types`
and `ocpp21messages`): it enables every linter (`default: all`) and every
revive rule. Only the module names in the `depguard` and `wrapcheck`
settings, and the `exhaustruct` type list, differ. Change a rule in every
repository in the same way. Fix a finding instead of excluding it; add a
`//nolint:<linter> // <reason>` comment only where the spec or the layout of
the code needs it, and give the reason.

## What to include in PRs

### OCPP-J compliance changes

When changing a rule of the message structure or of the JSON form of a
payload, include:

- The section, table or errata item of OCPP 2.0.1 Part 4, or a short
  excerpt.
- For a payload: the Action and whether it affects the Request and/or the
  Response.
- The wire message that shows the problem.
- A minimal failing test demonstrating the previous behavior.
- Updated tests proving the new behavior (and no regressions).

### Adding new public API

- Add public API tests beside the code, in `package <name>_test`.
- Add examples only when they improve discoverability.
- Follow the constructor + validation pattern (`New*` returns `(T, error)`).

### Concurrency / immutability

If your change touches pointers, slices or maps:

- Ensure constructors do not store caller-owned references.
- Update the race tests (`race_*_test.go`) to cover the new or changed
  aliasing behavior.

## Naming

Go names use the spelling of OCPP 2.0.1: `MessageId` (Part 4, Table 4),
`IdToken`, `EvseId`. `golangci.yml` allows the initialisms "Id" and "Url"
for this reason.

## Tests

Follow [docs/testing.md](docs/testing.md). A change adds the tests that
its section 3 asks for, in the same pull request, in a file of the right
level. Run `make check` before you push; `make test-fuzz` and
`make test-bench` when you touch a parser or a named hot path.

The payload fuzzer decodes each of the 128 payloads with `DecodeRequest` or
`DecodeResponse`. Each input that decodes must encode, and the encoded
payload must decode and encode again to the same bytes. Each error must
hold a `*PayloadError` with an ErrorCode of Table 8. Its seeds,
`testdata/seeds/payloads.json`, are the payloads of `testdata/payloads`:
change both together.

## API changes

The "Checks" job of CI compares the exported API of every pull request with its
base commit. An incompatible change fails the job, unless a commit of the pull
request declares it breaking, in the Conventional Commits form (`type!:` in the
subject or a `BREAKING CHANGE:` footer). The module path stays
`github.com/evcorehq/ocpp201j` in every v0 and v1 release, also after a breaking
change before v1.0.0. From v2.0.0 on, Go needs the major version of the release
at the end of the path: `github.com/evcorehq/ocpp201j/v2` for v2,
`github.com/evcorehq/ocpp201j/v3` for v3. Run it locally before you open a pull
request:

- `make api-diff` compares your working tree with `origin/main`
  (set `API_BASE` to compare with another git ref).
- `make release-check` compares a clean tree with the latest release tag and
  suggests the next version. Run it before you tag a release and copy the
  incompatible changes into the release notes.

Name every incompatible change in the pull request description.

## Contributor License Agreement

By opening a pull request you accept the
[Contributor License Agreement](CLA.md). It assigns the copyright of your
contribution to Alexis Sánchez, the copyright holder, so that the project can
stay under one license holder and be relicensed in the future.

## Pull requests

- Keep PRs focused and small where possible.
- Ensure Markdown changes pass `make lint-md`.
- Prefer atomic tests (one behavior per test function).
- Add a line to the `Unreleased` section of `CHANGELOG.md` for every change
  to the public API or to a validation rule, under the heading that fits:
  `⚠ BREAKING CHANGES`, `Features`, `Bug Fixes`, `Documentation` or
  `Build System` (the Conventional Changelog groups). Name the message or
  function, say what changed, cite the spec section and link the pull
  request. Say when the change breaks code written for an earlier version.

## Releasing

Releases follow the same steps as in the other OCPP libraries.
Only the maintainer releases, from a machine with GPG set up, because every
tag is signed and annotated.

1. Move the `Unreleased` lines of `CHANGELOG.md` to a new section for the
   version, on a branch named `release/vX.Y.Z`. A push to that branch starts
   the Full tests workflow. Open a pull request, and merge it when CI and
   Full tests pass.
2. Run `make release-check` on `main` and check the suggested version.
3. Run `scripts/release.sh vX.Y.Z` on an up-to-date `main`. The script checks
   the tree, finds the `CHANGELOG.md` section of the version, and checks that
   Full tests passed for the same files. It then runs `make check test`, creates
   the signed tag, pushes it and publishes the GitHub release with that section
   as notes. If another change went into `main` after the release branch, run
   Full tests on `main` first: `gh workflow run full-tests.yml --ref main`.

The Release workflow checks that a pushed `v*` tag is annotated and that
`git tag -v` accepts its signature, using the GPG keys of the maintainer's
GitHub account (`https://github.com/aasanchez.gpg`). It then creates the GitHub
release from `CHANGELOG.md` if the script did not.

## Code of Conduct

This project follows [CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md).

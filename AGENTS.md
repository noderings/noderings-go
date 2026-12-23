# noderings-go

Go SDK for the NodeRings API. Public module: exported names, signatures and error strings are API.

## Commands

- `make check`: full gate (lint, `go mod tidy -diff`, generated-code drift, `go vet`, `go test -race`). Run before finishing.
- `make lint`: golangci-lint v2.16.0, also with `--build-tags live`. Format problems are lint findings.
- `make fmt`: fix formatting (gofumpt, goimports).
- One package: `golangci-lint run ./internal/gen` and `go test -race -run TestName .`
- `make hooks`: enable the pre-push lint hook (once per clone).

Live tests (`-tags live`) call the real API and need `NODERINGS_TOKEN`. Do not run them unless asked.

## Generated code

`zz_generated_*.go` are written by `internal/gen` from `api/openapi.json`. Never edit them by hand:
change the generator or the spec, then run `go generate ./...`. `make check` fails when they are stale.

## Rules

- Never silence a check (nolint, eslint-disable, noqa, type: ignore, `as any`, rubocop:disable) to get
  green. Fix the cause. A suppression needs the specific rule name and a reason, for example
  `//nolint:gosec // G404: retry jitter needs no cryptographic randomness`.
- Do not rename or remove exported identifiers, or change error strings, without a changelog entry.
- No new dependencies: the module has none outside the standard library.

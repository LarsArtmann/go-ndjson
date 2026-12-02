# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/).

## [Unreleased]

### Added

- Nothing yet.

### Fixed

- Nothing yet.

## [0.1.0] - 2026-12-02

### Added

- `loader.ErrOversizedLine` sentinel, reported (alongside `bufio.ErrTooLong`) when the first line exceeds the 1 MB cap, matching the root package's `ErrOversizedLine`
- Godoc examples for `Read` and `Detect` (`example_test.go`, `loader/example_test.go`)
- `FuzzDetect`: format detection never panics, never returns `FormatAuto` without an error, and every error wraps a sentinel
- Line-ending matrix tests (LF, CRLF, no trailing newline, blank and whitespace-only lines, mixed endings)
- GitHub Actions CI (`.github/workflows/ci.yml`) running every flake gate: `nix flake check`, build, vet, lint, test, test with race detector, govulncheck, README example compilation and actionlint
- Flake apps `readme-check`, `bench`, `bench-compare` and `actionlint`; benchmark baseline in `docs/benchmarks/`
- Pinned golangci-lint linter set (`.golangci.yml`), GitHub issue templates, `docs/DOMAIN_LANGUAGE.md`
- `BenchmarkRead` and `BenchmarkDetect` benchmarks tracking per-line parse and detection overhead

### Changed

- **Breaking:** `loader.Detect` now probes key presence instead of non-empty values: any top-level `"version"` key marks a JSON report (so `{"version":""}` is a report, not NDJSON), any `"event_type"` key marks NDJSON events; when both keys are present, `"event_type"` wins because events may carry their own `"version"` field
- **Breaking:** ambiguous input no longer silently defaults: an object with neither signature key, a non-object first line (text, arrays, scalars), or blank-line-only garbage fails with `loader.ErrUnknownFormat`; only unparseable first lines starting with `{` remain classified as multi-line JSON reports (decided: the brace fallback lets the downstream JSON parser report the real syntax error, e.g. for duplicate keys)
- **Breaking:** errors returned by the `Read` validate callback are now wrapped with the line number (`ndjson line 2: ...`) instead of returned verbatim; `errors.Is` still matches the original error
- Scanner buffers in `Read` and `Detect` start at 64 KB instead of 1 MB and grow on demand up to the cap; `Detect` no longer allocates ~1 MB per call for a short first line
- Relaxed the `go` directive from `1.26.4` to `1.26`, then raised to `1.27` together with the flake toolchain (`go_1_27`), which fixes `nix run .#vulncheck` failing to type-check the 1.27 standard library
- `FormatAuto` is documented as the zero value that never accompanies a successful `Detect`

### Fixed

- `loader.Detect` error previews no longer cut inside a multi-byte UTF-8 rune
- `Read`'s doc comment now states the actual contract: each line holds one JSON value that must unmarshal into `T` (arrays and scalars are accepted)
- `nix run .#lint` and `nix run .#vulncheck` now bundle the Go toolchain, fixing the first CI run's failure (`go: unknown GOEXPERIMENT jsonv2`) caused by the runner's system Go lacking jsonv2 support

### Security

- GitHub Actions pinned to full commit SHAs (`actions/checkout`, `DeterminateSystems/nix-installer-action`)

## [0.0.1] - 2026-07-23

### Added

- `ndjson.Read[T]` generic function: parses newline-delimited JSON into a typed slice with optional per-line validation callback
- Blank line skipping with distinct sentinel errors: `ErrEmpty` (no data) vs `ErrNoEvents` (only blank lines)
- `ErrOversizedLine` sentinel error with 1 MB line cap (`MaxLineBytes`)
- `loader.Detect` format detection: classifies raw bytes as JSON Report (`"version"` key) vs NDJSON Event stream (`"event_type"` key)
- `loader.Format` type with `FormatAuto`, `FormatJSON`, `FormatNDJSON` constants
- Fuzz test (`FuzzRead`) ensuring the reader never panics on arbitrary input

[Unreleased]: https://github.com/larsartmann/go-ndjson/compare/v0.1.0...HEAD
[0.1.0]: https://github.com/larsartmann/go-ndjson/compare/v0.0.1...v0.1.0
[0.0.1]: https://github.com/larsartmann/go-ndjson/releases/tag/v0.0.1

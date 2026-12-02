# AGENTS.md

Non-obvious context for AI sessions working in `github.com/larsartmann/go-ndjson`.

## What This Is

A Go **library** (not an application) for reading newline-delimited JSON. Two packages, no dependencies:

- **`ndjson`** (root) — generic streaming reader. `Read[T any]` parses NDJSON into `[]T` with an optional per-line validation callback.
- **`loader`** — format detection. `Detect([]byte)` inspects the first non-blank line to classify content as JSON Report (has `"version"` key) vs NDJSON Event stream (has `"event_type"` key), decided by key presence with `"event_type"` winning ties. Ambiguous input fails with `ErrUnknownFormat`; an unparseable line starting with `{` is deliberately classified as JSON (brace fallback) so the downstream parser surfaces the real syntax error. `loader.ErrOversizedLine` wraps `bufio.ErrTooLong`.

Vocabulary lives in `docs/DOMAIN_LANGUAGE.md` (Event, Report, line, signature key, ambiguous, cap). Use those terms in code, errors and docs.

## Toolchain: Go 1.27 via the flake

`go.mod` declares `go 1.27` and the flake uses `pkgs.go_1_27`. Before 2026-12-02 the flake
pinned `go_1_26`: plain `go` commands silently auto-downloaded 1.27 (GOTOOLCHAIN), but
prebuilt analysis tools (`govulncheck`, `golangci-lint`) type-checked the 1.27 stdlib with a
1.26 loader and failed. Keep `goPkg` in `flake.nix` at or above the `go.mod` directive.

## Critical Gotcha: GOEXPERIMENT=jsonv2

The code imports **`encoding/json/v2`**, which is behind a build constraint. It requires:

```bash
GOEXPERIMENT=jsonv2
```

Without it, `go build` and `go test` fail with `build constraints exclude all Go files in .../encoding/json/v2`. **This is NOT a Go version problem** — the v2 package simply ships behind the experiment flag.

**The flake.nix handles this automatically** — all apps (`nix run .#test`, `nix run .#build`, etc.) and the devShell set `GOEXPERIMENT=jsonv2` for you. If running raw `go` commands outside the flake, you must `export GOEXPERIMENT=jsonv2` first.

**Tool-wrapping apps must also bundle the Go toolchain.** `golangci-lint` and `govulncheck` shell out to whatever `go` is on PATH to load packages — without `goPkg` in the app's `runtimeInputs`, a foreign Go (e.g. the CI runner's system Go) rejects the flags or fails on the stdlib. This bug failed the first CI run (2026-09-07) and, in its stdlib-mismatch form, `nix run .#vulncheck` until 2026-12-02. Any new flake app that wraps a Go-analysis tool needs `goPkg` in its `runtimeInputs`.

## Editor Gotcha: gopls stdversion Warnings (historical)

The `[stdversion] json.Unmarshal requires go1.27 or later` warnings existed only while the
module directive was `go 1.26`. Since the directive is `1.27` they should be gone; if they
return, check `go.mod` before touching imports.

## Formatting: Two Systems

- **Go + Nix**: treefmt (gofumpt, goimports, golines, nixfmt), enforced by `nix flake check`.
- **Markdown + JSON + YAML**: configured separately in `dprint.json` (`nix run nixpkgs#dprint fmt`) — not wired into the flake, pending owner decision (TODO #12). `CHANGELOG.md` is excluded from dprint.
- **YAML linters**: `actionlint` for workflows (`nix run .#actionlint`), CI step included.
- **golangci-lint**: linter set pinned in `.golangci.yml` (v2 config; formatters excluded because treefmt owns them).

## Commands

All commands go through `flake.nix`:

```bash
nix run .#test          # run tests (GOEXPERIMENT baked in)
nix run .#test-race     # with race detector
nix run .#build         # go build ./...
nix run .#lint          # golangci-lint run ./...
nix run .#vet           # go vet ./...
nix run .#coverage      # test + coverage report
nix run .#vulncheck     # govulncheck ./...
nix run .#readme-check  # compile every Go block in README.md
nix run .#actionlint    # lint .github/workflows
nix run .#bench         # benchmarks, 10 runs x -cpu 1,2,4 (pipe to a file)
nix run .#bench-compare # current tree vs docs/benchmarks/baseline.txt via benchstat
nix run .#clean         # trash coverage.out + clean test cache
nix flake check         # validate flake + treefmt formatting check
nix develop             # enter devShell (GOEXPERIMENT pre-set)
```

Raw `go` commands work if you set the flag: `GOEXPERIMENT=jsonv2 go test ./...`

## Architecture & Data Flow

```
raw bytes/io.Reader
      │
      ├── loader.Detect([]byte) ──► Format (JSON | NDJSON; Auto only with an error)
      │        probes first non-blank line for "version" vs "event_type"
      │
      └── ndjson.Read[T](io.Reader, validate) ──► ([]T, error)
               bufio.Scanner (64 KB start, 1 MB cap) → json.Unmarshal per line → validate callback → collect
```

The two packages are independent: `loader` only classifies bytes; `ndjson` only parses. Callers compose them (detect format, then read if NDJSON).

## Conventions

- **Generics over interfaces**: `Read[T any]` is the core API. Pass an explicit type parameter when `validate` is nil (`Read[testEvent](reader, nil)`) since type inference needs the callback to pin `T`.
- **Sentinel errors** checked with `errors.Is`: `ErrEmpty`, `ErrNoEvents`, `ErrOversizedLine` (root); `ErrNoContent`, `ErrUnknownFormat` (loader).
- **1 MB line cap**: `MaxLineBytes = 1 << 20` — public in root, unexported `maxScanBytes` twin in loader; `loader.ErrOversizedLine` mirrors the root sentinel.
- **Validate errors are wrapped**: `Read` wraps callback errors as `ndjson line N: <err>`; `errors.Is` still matches. Do not return callback errors verbatim.
- **README examples are compiled in CI** (`scripts/check-readme-examples.sh`): a `go` block with a `package` clause is built standalone; a fragment is compiled as the body of a synthetic `main` whose scope provides `fmt`, `strings`, `errors`, `io`, `ndjson`, `loader`, `reader`, `data`, `Event`. Imports at the top of a fragment are lifted into the harness.
- **External test packages**: tests live in `*_test.go` with `package ndjson_test`, importing the library by path.
- **Fuzz tests**: `FuzzRead` (reader never panics, never returns events alongside an error) and `FuzzDetect` (never returns `FormatAuto` on success, every error wraps a sentinel).
- **Benchmarks**: `nix run .#bench-compare` is required in the PR for parse/detect-path changes; baselines live in `docs/benchmarks/`, benchmarks are not a CI gate (noisy runners).
- **Release**: see CONTRIBUTING.md "Release Process"; annotated tags, pre-1.0 releases marked `--prerelease`, compare links in the CHANGELOG footer.

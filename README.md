# go-ndjson

[![CI](https://github.com/larsartmann/go-ndjson/actions/workflows/ci.yml/badge.svg)](https://github.com/larsartmann/go-ndjson/actions/workflows/ci.yml)

> Parse newline-delimited JSON into typed Go slices with optional per-line validation and format auto-detection.

## Why

NDJSON (one JSON object per line) is the standard streaming format for logs, events, and audit trails. Go's stdlib has no first-class reader for it. This library fills that gap with a generic, dependency-free API that validates each line as it parses and distinguishes empty input from all-blank input via distinct sentinel errors.

## Installation

```bash
go get github.com/larsartmann/go-ndjson
```

Requires Go 1.27+ with `GOEXPERIMENT=jsonv2` (the `encoding/json/v2` package is currently experimental).

## Quick start

```go
package main

import (
	"fmt"
	"strings"

	"github.com/larsartmann/go-ndjson"
)

type Event struct {
	EventType string `json:"event_type"`
	Phase     string `json:"phase"`
}

func main() {
	input := `{"event_type":"start","phase":"before"}
{"event_type":"end","phase":"after"}`

	events, err := ndjson.Read[Event](strings.NewReader(input), nil)
	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Printf("%d events\n", len(events)) // 2 events
}
```

> The explicit type parameter is required when `validate` is nil: type inference pins `T` from the callback, and `nil` gives it nothing to infer from.

## Usage

### With per-line validation

Pass a callback to validate each parsed object. The callback receives the 1-based line number:

```go
events, err := ndjson.Read(reader, func(lineNum int, e Event) error {
	if e.EventType != "start" && e.EventType != "end" {
		return fmt.Errorf("line %d: unknown event_type %q", lineNum, e.EventType)
	}
	return nil
})
```

### Format detection

The `loader` package detects whether raw bytes are a single JSON report or an NDJSON event stream. Detection probes the first non-blank line and decides by key presence, not value: any `"version"` key marks a report, any `"event_type"` key marks events; when both are present, `"event_type"` wins. Ambiguous input (neither key, or a first line that is not a JSON object) fails with `ErrUnknownFormat` instead of guessing:

```go
import "github.com/larsartmann/go-ndjson/loader"

format, err := loader.Detect(data)
if err != nil {
	// ErrNoContent (no data) or ErrUnknownFormat (ambiguous input)
	return
}

switch format {
case loader.FormatJSON:
	// single JSON report (has a "version" key)
case loader.FormatNDJSON:
	// newline-delimited events (has an "event_type" key)
}
```

### Error handling

Every failure is reported through a sentinel that `errors.Is` recognises, so callers branch on cause rather than on message text. Parse errors and errors returned by your `validate` callback are wrapped with the 1-based line number (`ndjson line 2: ...`) and still match the original error.

```go
events, err := ndjson.Read[Event](reader, nil)
switch {
case errors.Is(err, ndjson.ErrEmpty):
	// input contained no data
case errors.Is(err, ndjson.ErrNoEvents):
	// all lines were blank
case errors.Is(err, ndjson.ErrOversizedLine):
	// a line exceeded 1 MB
}
```

**Line size cap.** A single line may be at most 1 MB (`ndjson.MaxLineBytes`). Input that exceeds it fails with `ErrOversizedLine` rather than consuming unbounded memory; nothing is parsed partially. The `loader` package enforces the same cap on the first line and reports it as `loader.ErrOversizedLine`.

## Development

```bash
nix develop            # devShell with Go and GOEXPERIMENT set
nix run .#test         # tests (also: test-race, lint, vet, build, coverage, vulncheck)
nix run .#readme-check # compiles every Go block in this README
nix run .#bench        # benchmarks; see CONTRIBUTING.md for the baseline workflow
```

## License

Proprietary — see [LICENSE](LICENSE).

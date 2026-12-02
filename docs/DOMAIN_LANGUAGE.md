# Domain Language

The vocabulary of go-ndjson. Code, docs, tests, errors and commit messages use
these terms with exactly these meanings.

## Core terms

| Term               | Meaning                                                                                                                                                  |
| ------------------ | -------------------------------------------------------------------------------------------------------------------------------------------------------- |
| **NDJSON**         | Newline-Delimited JSON: one JSON value per line. Blank lines carry no value and are skipped.                                                             |
| **Event**          | A single NDJSON line in the audit-log ecosystem this library serves: a JSON object with an `"event_type"` key. To `Read` it is simply a `T`.             |
| **Report**         | A single JSON document, usually pretty-printed over several lines, with a top-level `"version"` key.                                                     |
| **Line**           | One newline-terminated record of the input. Numbered from 1, blank lines included.                                                                       |
| **Blank line**     | A line containing only whitespace. Skipped by `Read` and `Detect`.                                                                                       |
| **Validate**       | The optional per-line callback passed to `Read`. Runs after a successful unmarshal and receives the line number and the parsed value.                    |
| **Detect**         | Classifying raw bytes as Report or Event stream by probing the first non-blank line.                                                                     |
| **Signature key**  | `"version"` (Report) or `"event_type"` (Event stream). Presence decides, not value. `"event_type"` wins when both are present.                           |
| **Ambiguous**      | A first non-blank line that is not a JSON object, or an object with neither signature key. `Detect` rejects it with `ErrUnknownFormat`.                  |
| **Brace fallback** | The deliberate exception for ambiguity: an unparseable line that starts with `{` is classified as a Report so the real syntax error surfaces downstream. |
| **Cap**            | `MaxLineBytes`, 1 MB. The largest line `Read` or `Detect` will scan.                                                                                     |

## Errors

| Sentinel           | Package  | Meaning                               |
| ------------------ | -------- | ------------------------------------- |
| `ErrEmpty`         | `ndjson` | Input contained no bytes at all.      |
| `ErrNoEvents`      | `ndjson` | Input had lines, all of them blank.   |
| `ErrOversizedLine` | both     | A line exceeded the cap.              |
| `ErrNoContent`     | `loader` | `Detect` input had no non-blank line. |
| `ErrUnknownFormat` | `loader` | `Detect` input was ambiguous.         |

## Formats

| Constant       | Meaning                                                                               |
| -------------- | ------------------------------------------------------------------------------------- |
| `FormatJSON`   | A Report.                                                                             |
| `FormatNDJSON` | An Event stream.                                                                      |
| `FormatAuto`   | The zero value. Never returned by a successful `Detect`; ignore it when `err != nil`. |

## Anti-language

Avoid these; use the term on the right instead.

| Avoid                     | Use                          |
| ------------------------- | ---------------------------- |
| record / entry / item     | event, line, or value        |
| parse error (unqualified) | line error (`ndjson line N`) |
| JSON file                 | report                       |
| stream (for a byte slice) | NDJSON input                 |

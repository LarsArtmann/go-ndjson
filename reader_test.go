package ndjson_test

import (
	"bytes"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/larsartmann/go-ndjson"
)

type testEvent struct {
	EventType string `json:"event_type"`
	Phase     string `json:"phase"`
}

func validateTestEvent(lineNum int, evt testEvent) error {
	knownEvents := map[string]bool{"start": true, "end": true}
	knownPhases := map[string]bool{"before": true, "after": true}

	if evt.EventType != "" && !knownEvents[evt.EventType] {
		return fmt.Errorf("line %d: unknown event_type: %q", lineNum, evt.EventType)
	}

	if evt.Phase != "" && !knownPhases[evt.Phase] {
		return fmt.Errorf("line %d: unknown phase: %q", lineNum, evt.Phase)
	}

	return nil
}

func TestRead_SingleEvent(t *testing.T) {
	t.Parallel()

	input := `{"event_type":"start","phase":"before"}`

	events, err := ndjson.Read(strings.NewReader(input), validateTestEvent)
	if err != nil {
		t.Fatalf("Read failed: %v", err)
	}

	if len(events) != 1 {
		t.Fatalf("expected 1 event, got %d", len(events))
	}

	if events[0].EventType != "start" {
		t.Errorf("expected EventType %q, got %q", "start", events[0].EventType)
	}
}

func TestRead_MultipleEvents(t *testing.T) {
	t.Parallel()

	input := `{"event_type":"start","phase":"before"}` + "\n" +
		`{"event_type":"end","phase":"after"}`

	events, err := ndjson.Read(strings.NewReader(input), validateTestEvent)
	if err != nil {
		t.Fatalf("Read failed: %v", err)
	}

	if len(events) != 2 {
		t.Fatalf("expected 2 events, got %d", len(events))
	}

	if events[0].EventType != "start" {
		t.Errorf("event 0: expected EventType %q, got %q", "start", events[0].EventType)
	}

	if events[1].EventType != "end" {
		t.Errorf("event 1: expected EventType %q, got %q", "end", events[1].EventType)
	}
}

func TestRead_BlankLinesSkipped(t *testing.T) {
	t.Parallel()

	input := "\n\n" + `{"event_type":"start","phase":"before"}` + "\n\n\n"

	events, err := ndjson.Read(strings.NewReader(input), validateTestEvent)
	if err != nil {
		t.Fatalf("Read failed: %v", err)
	}

	if len(events) != 1 {
		t.Fatalf("expected 1 event after blank lines, got %d", len(events))
	}
}

func TestRead_EmptyInput(t *testing.T) {
	t.Parallel()

	_, err := ndjson.Read(strings.NewReader(""), validateTestEvent)
	if !errors.Is(err, ndjson.ErrEmpty) {
		t.Fatalf("expected ErrEmpty, got %v", err)
	}
}

func TestRead_OnlyBlankLines(t *testing.T) {
	t.Parallel()

	_, err := ndjson.Read(strings.NewReader("\n\n\n"), validateTestEvent)
	if !errors.Is(err, ndjson.ErrNoEvents) {
		t.Fatalf("expected ErrNoEvents, got %v", err)
	}
}

func TestRead_MalformedJSON(t *testing.T) {
	t.Parallel()

	input := `{"event_type":"start","phase":"before"}` + "\n" + "not json"

	_, err := ndjson.Read(strings.NewReader(input), validateTestEvent)
	if err == nil {
		t.Fatal("expected error for malformed JSON, got nil")
	}

	if !strings.Contains(err.Error(), "line 2") {
		t.Errorf("expected error to reference line 2, got: %v", err)
	}
}

func TestRead_OversizedLine(t *testing.T) {
	t.Parallel()

	huge := strings.Repeat(`{"event_type":"start","phase":"before"}`, 100000)

	_, err := ndjson.Read(strings.NewReader(huge), validateTestEvent)
	if !errors.Is(err, ndjson.ErrOversizedLine) {
		t.Fatalf("expected ErrOversizedLine, got %v", err)
	}
}

func TestRead_ValidationRejectsUnknownEventType(t *testing.T) {
	t.Parallel()

	input := `{"event_type":"bogus","phase":"before"}`

	_, err := ndjson.Read(strings.NewReader(input), validateTestEvent)
	if err == nil {
		t.Fatal("expected validation error for unknown event_type, got nil")
	}

	if !strings.Contains(err.Error(), "bogus") {
		t.Errorf("expected error to mention %q, got: %v", "bogus", err)
	}
}

func TestRead_ValidationRejectsUnknownPhase(t *testing.T) {
	t.Parallel()

	input := `{"event_type":"start","phase":"bogus"}`

	_, err := ndjson.Read(strings.NewReader(input), validateTestEvent)
	if err == nil {
		t.Fatal("expected validation error for unknown phase, got nil")
	}

	if !strings.Contains(err.Error(), "bogus") {
		t.Errorf("expected error to mention %q, got: %v", "bogus", err)
	}
}

func TestRead_NilValidatorSkipsValidation(t *testing.T) {
	t.Parallel()

	// Unknown event_type would fail validation, but nil skips it.
	input := `{"event_type":"bogus","phase":"before"}`

	events, err := ndjson.Read[testEvent](strings.NewReader(input), nil)
	if err != nil {
		t.Fatalf("Read with nil validate failed: %v", err)
	}

	if len(events) != 1 {
		t.Fatalf("expected 1 event, got %d", len(events))
	}
}

func TestRead_CarriageReturns(t *testing.T) {
	t.Parallel()

	input := "{\"event_type\":\"start\",\"phase\":\"before\"}\r\n"

	events, err := ndjson.Read(strings.NewReader(input), validateTestEvent)
	if err != nil {
		t.Fatalf("Read failed: %v", err)
	}

	if len(events) != 1 {
		t.Fatalf("expected 1 event with CR, got %d", len(events))
	}
}

func TestRead_NoTrailingNewline(t *testing.T) {
	t.Parallel()

	input := `{"event_type":"start","phase":"before"}`

	events, err := ndjson.Read(strings.NewReader(input), validateTestEvent)
	if err != nil {
		t.Fatalf("Read failed: %v", err)
	}

	if len(events) != 1 {
		t.Fatalf("expected 1 event without trailing newline, got %d", len(events))
	}
}

// BenchmarkRead tracks per-line parsing overhead over a fixed 10k-event file.
func BenchmarkRead(b *testing.B) {
	const eventCount = 10_000

	var buf bytes.Buffer
	for i := range eventCount {
		fmt.Fprintf(&buf, `{"event_type":"start","phase":"before","seq":%d}`+"\n", i)
	}

	payload := buf.Bytes()

	b.SetBytes(int64(len(payload)))
	b.ReportAllocs()
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		events, err := ndjson.Read[testEvent](bytes.NewReader(payload), nil)
		if err != nil {
			b.Fatal(err)
		}

		if len(events) != eventCount {
			b.Fatalf("got %d events, want %d", len(events), eventCount)
		}
	}
}

func TestRead_ValidationErrorCarriesLineNumber(t *testing.T) {
	t.Parallel()

	sentinel := errors.New("unknown phase")

	input := `{"event_type":"start","phase":"before"}` + "\n" + `{"event_type":"start","phase":"bogus"}`

	_, err := ndjson.Read(strings.NewReader(input), func(_ int, evt testEvent) error {
		if evt.Phase == "bogus" {
			return sentinel
		}

		return nil
	})
	if !errors.Is(err, sentinel) {
		t.Fatalf("expected wrapped sentinel, got %v", err)
	}

	if !strings.Contains(err.Error(), "line 2") {
		t.Errorf("expected error to reference line 2, got: %v", err)
	}
}

func TestRead_AcceptsAnyJSONValueShape(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		input string
		want  any
	}{
		{"array element", `["a","b"]`, []any{"a", "b"}},
		{"object element", `{"a":"b"}`, map[string]any{"a": "b"}},
		{"string scalar", `"hello"`, "hello"},
		{"number", "42.5", 42.5},
		{"boolean", "true", true},
		{"null", "null", nil},
	}

	for _, tt := range tests {
		got, err := ndjson.Read[any](strings.NewReader(tt.input), nil)
		if err != nil {
			t.Errorf("%s: Read failed: %v", tt.name, err)

			continue
		}

		if len(got) != 1 || fmt.Sprint(got[0]) != fmt.Sprint(tt.want) {
			t.Errorf("%s: got %v, want [%v]", tt.name, got, tt.want)
		}
	}
}

func TestRead_RejectsTrailingDataOnLine(t *testing.T) {
	t.Parallel()

	_, err := ndjson.Read[testEvent](strings.NewReader(`{"event_type":"start"} trailing`), nil)
	if err == nil {
		t.Fatal("expected error for trailing data after JSON value, got nil")
	}

	if !strings.Contains(err.Error(), "line 1") {
		t.Errorf("expected error to reference line 1, got: %v", err)
	}
}

func TestRead_LineEndingMatrix(t *testing.T) {
	t.Parallel()

	const (
		eventA = `{"event_type":"start","phase":"before"}`
		eventB = `{"event_type":"end","phase":"after"}`
	)

	type ending struct {
		name      string
		separator string
	}

	endings := []ending{
		{"LF", "\n"},
		{"CRLF", "\r\n"},
		{"LF, no trailing newline", "\n"},
	}

	tests := []struct {
		name       string
		input      string
		wantCount  int
		wantErr    error
		lineEnding ending
	}{
		{"single line", eventA + "\n", 1, nil, endings[0]},
		{"single line, no trailing newline", eventA, 1, nil, endings[0]},
		{"leading blank", "\n" + eventA + "\n", 1, nil, endings[0]},
		{"trailing blank", eventA + "\n\n", 1, nil, endings[0]},
		{"blank between", eventA + "\n\n" + eventB + "\n", 2, nil, endings[0]},
		{"whitespace-only lines", "  \n\t\n" + eventA + "\n  \n", 1, nil, endings[0]},
		{"blank only", "\n\n\n", 0, ndjson.ErrNoEvents, endings[0]},
		{"single line", eventA + "\r\n", 1, nil, endings[1]},
		{"no trailing newline", eventA, 1, nil, endings[1]},
		{"leading blank", "\r\n" + eventA + "\r\n", 1, nil, endings[1]},
		{"trailing blank", eventA + "\r\n\r\n", 1, nil, endings[1]},
		{"blank between", eventA + "\r\n\r\n" + eventB + "\r\n", 2, nil, endings[1]},
		{"whitespace-only lines", "  \r\n\t\r\n" + eventA + "\r\n  \r\n", 1, nil, endings[1]},
		{"blank only", "\r\n\r\n\r\n", 0, ndjson.ErrNoEvents, endings[1]},
		{"leading blank", "\n" + eventA, 1, nil, endings[2]},
		{"blank between", eventA + "\n\n" + eventB, 2, nil, endings[2]},
		{"mixed endings", eventA + "\r\n\n" + eventB, 2, nil, endings[2]},
	}

	for _, tt := range tests {
		events, err := ndjson.Read(strings.NewReader(tt.input), validateTestEvent)
		if !errors.Is(err, tt.wantErr) {
			t.Errorf("%s (%s): got error %v, want %v", tt.name, tt.lineEnding.name, err, tt.wantErr)

			continue
		}

		if len(events) != tt.wantCount {
			t.Errorf(
				"%s (%s): got %d events, want %d",
				tt.name,
				tt.lineEnding.name,
				len(events),
				tt.wantCount,
			)
		}
	}

	if _, err := ndjson.Read[testEvent](
		strings.NewReader(""),
		nil,
	); !errors.Is(
		err,
		ndjson.ErrEmpty,
	) {
		t.Errorf("empty input: got %v, want ErrEmpty", err)
	}
}

func TestRead_LineLargerThanInitialBuffer(t *testing.T) {
	t.Parallel()

	padding := strings.Repeat("x", 128<<10)
	input := `{"event_type":"start","pad":"` + padding + `"}` + "\n" +
		`{"event_type":"end","phase":"after"}` + "\n"

	events, err := ndjson.Read(strings.NewReader(input), validateTestEvent)
	if err != nil {
		t.Fatalf("Read failed on a 128 KB line: %v", err)
	}

	if len(events) != 2 {
		t.Fatalf("expected 2 events, got %d", len(events))
	}
}

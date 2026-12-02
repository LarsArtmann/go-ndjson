package loader_test

import (
	"errors"
	"testing"

	"github.com/larsartmann/go-ndjson/loader"
)

// FuzzDetect fuzzes format detection with arbitrary input. Detect must never
// panic, must return one of the two concrete formats on success, and must
// return FormatAuto only alongside an error.
func FuzzDetect(f *testing.F) {
	seeds := []string{
		`{"version":"0.2.0"}`,
		`{"event_type":"start"}`,
		`{"event_type":"start","version":"0.2.0"}`,
		`{"version":""}`,
		`{"version":null}`,
		`{"version":1}`,
		`{"event_type":null}`,
		`{"name":"job"}`,
		`{}`,
		"hello world",
		"[1,2,3]",
		"42",
		`"hello"`,
		"null",
		"{\n  \"version\": \"0.2.0\"\n}",
		`{"broken"`,
		`{"version":"1","version":"2"}`,
		`{"pad":"€€€€€€€€€€€€€€€€€€€€€€€€€€"}`,
		"\n\n  \n" + `{"version":"0.1.0"}`,
		"",
	}

	for _, seed := range seeds {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, input string) {
		format, err := loader.Detect([]byte(input))
		if err != nil {
			if format != loader.FormatAuto {
				t.Errorf("Detect returned %s alongside error %v", format, err)
			}

			if !errors.Is(err, loader.ErrNoContent) &&
				!errors.Is(err, loader.ErrUnknownFormat) &&
				!errors.Is(err, loader.ErrOversizedLine) {
				t.Errorf("Detect error wraps no sentinel: %v", err)
			}

			return
		}

		if format != loader.FormatJSON && format != loader.FormatNDJSON {
			t.Errorf("Detect succeeded with format %s", format)
		}
	})
}

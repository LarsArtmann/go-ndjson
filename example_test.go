package ndjson_test

import (
	"errors"
	"fmt"
	"strings"

	"github.com/larsartmann/go-ndjson"
)

type exampleEvent struct {
	EventType string `json:"event_type"`
	Phase     string `json:"phase"`
}

func ExampleRead() {
	input := `{"event_type":"start","phase":"before"}
{"event_type":"end","phase":"after"}`

	events, err := ndjson.Read[exampleEvent](strings.NewReader(input), nil)
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Printf("%d events\n", len(events))
	// Output: 2 events
}

func ExampleRead_validation() {
	input := `{"event_type":"start","phase":"before"}
{"event_type":"end","phase":"sideways"}`

	_, err := ndjson.Read(strings.NewReader(input), func(_ int, event exampleEvent) error {
		if event.Phase != "before" && event.Phase != "after" {
			return fmt.Errorf("unknown phase %q", event.Phase)
		}

		return nil
	})
	fmt.Println(err)
	// Output: ndjson line 2: unknown phase "sideways"
}

func ExampleRead_sentinelErrors() {
	for _, input := range []string{"", "\n\n", "{\"event_type\":\"start\"}\nnot json"} {
		_, err := ndjson.Read[exampleEvent](strings.NewReader(input), nil)

		switch {
		case errors.Is(err, ndjson.ErrEmpty):
			fmt.Println("no data")
		case errors.Is(err, ndjson.ErrNoEvents):
			fmt.Println("only blank lines")
		case err != nil:
			fmt.Println("parse error:", err)
		default:
			fmt.Println("parsed")
		}
	}
	// Output:
	// no data
	// only blank lines
	// parse error: ndjson line 2: jsontext: invalid character 'o' in literal null (expecting 'u') after offset 1
}

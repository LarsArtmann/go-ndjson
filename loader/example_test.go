package loader_test

import (
	"errors"
	"fmt"

	"github.com/larsartmann/go-ndjson/loader"
)

func ExampleDetect() {
	for _, data := range [][]byte{
		[]byte(`{"version":"0.2.0","services":[]}`),
		[]byte("{\"event_type\":\"start\"}\n{\"event_type\":\"end\"}"),
	} {
		format, err := loader.Detect(data)
		if err != nil {
			fmt.Println(err)

			continue
		}

		fmt.Println(format)
	}
	// Output:
	// json
	// ndjson
}

func ExampleDetect_unknownFormat() {
	_, err := loader.Detect([]byte(`{"name":"job","status":"ok"}`))
	fmt.Println(errors.Is(err, loader.ErrUnknownFormat), err)
	// Output: true cannot detect format: first line has neither an "event_type" nor a "version" key: "{\"name\":\"job\",\"status\":\"ok\"}"
}

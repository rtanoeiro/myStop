package models

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"testing"
	"time"
)

// All test data is in testdata/, taken from the PTV Swagger page
// (https://timetableapi.ptv.vic.gov.au/swagger/ui/index):
//
// decodeFile decodes testdata/<name> into v and returns the file's contents.
// A key in the file that v has no field for fails the test.
func decodeFile(t *testing.T, name string, v any) []byte {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("testdata", name))
	if err != nil {
		t.Fatal(err)
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		t.Fatalf("decoding %s into %T: %v", name, v, err)
	}
	return raw
}

// TestDecodeKeepsEveryValue decodes each file and encodes the result again.
// Every value in the file must come back unchanged, which shows the type has a
// correctly typed field for each one.
func TestDecodeKeepsEveryValue(t *testing.T) {
	files := []struct {
		name string
		new  func() any
	}{
		{"DeparturesResponse.example.json", func() any { return new(DeparturesResponse) }},
		{"DirectionsResponse.example.json", func() any { return new(DirectionsResponse) }},
		{"DisruptionModesResponse.example.json", func() any { return new(DisruptionModesResponse) }},
		{"DisruptionResponse.example.json", func() any { return new(DisruptionResponse) }},
		{"DisruptionsResponse.example.json", func() any { return new(DisruptionsResponse) }},
		{"ErrorResponse.example.json", func() any { return new(ErrorResponse) }},
		{"ErrorResponse.invalid-stop-400.json", func() any { return new(ErrorResponse) }},
		{"FareEstimateResponse.example.json", func() any { return new(FareEstimateResponse) }},
		{"OutletGeolocationResponse.example.json", func() any { return new(OutletGeolocationResponse) }},
		{"OutletResponse.example.json", func() any { return new(OutletResponse) }},
		{"RouteResponse.example.json", func() any { return new(RouteResponse) }},
		{"RouteResponse.route-1.json", func() any { return new(RouteResponse) }},
		{"RoutesResponse.all-routes.json", func() any { return new(RoutesResponse) }},
		{"RouteTypesResponse.all.json", func() any { return new(RouteTypesResponse) }},
		{"RouteTypesResponse.example.json", func() any { return new(RouteTypesResponse) }},
		{"RunResponse.example.json", func() any { return new(RunResponse) }},
		{"RunsResponse.example.json", func() any { return new(RunsResponse) }},
		{"SearchResult.example.json", func() any { return new(SearchResult) }},
		{"StoppingPattern.example.json", func() any { return new(StoppingPattern) }},
		{"StopResponse.example.json", func() any { return new(StopResponse) }},
		{"StopsByDistanceResponse.example.json", func() any { return new(StopsByDistanceResponse) }},
		{"StopsOnRouteResponse.example.json", func() any { return new(StopsOnRouteResponse) }},
		{"StopsOnRouteResponse.route-1-train.json", func() any { return new(StopsOnRouteResponse) }},
	}

	for _, f := range files {
		t.Run(f.name, func(t *testing.T) {
			decoded := f.new()
			raw := decodeFile(t, f.name, decoded)

			encoded, err := json.Marshal(decoded)
			if err != nil {
				t.Fatalf("encoding %T: %v", decoded, err)
			}
			var want, got any
			if err := json.Unmarshal(raw, &want); err != nil {
				t.Fatal(err)
			}
			if err := json.Unmarshal(encoded, &got); err != nil {
				t.Fatal(err)
			}
			for _, d := range changed("$", want, got) {
				t.Error(d)
			}
		})
	}
}

// changed lists the values in want (a decoded JSON file) that are missing or
// different in got (the same file after a round trip through a model type).
// path names the position in the document, starting at "$".
//
// A null in want is skipped, because a null decodes to a zero value. Keys that
// only got has are ignored, because a response need not include every field.
func changed(path string, want, got any) []string {
	switch w := want.(type) {
	case nil:
		return nil

	case map[string]any:
		g, ok := got.(map[string]any)
		if !ok {
			return []string{fmt.Sprintf("%s: want an object, got %T", path, got)}
		}
		keys := make([]string, 0, len(w))
		for k := range w {
			keys = append(keys, k)
		}
		sort.Strings(keys)

		var out []string
		for _, k := range keys {
			gv, ok := g[k]
			if !ok {
				out = append(out, fmt.Sprintf("%s.%s: value dropped", path, k))
				continue
			}
			out = append(out, changed(path+"."+k, w[k], gv)...)
		}
		return out

	case []any:
		g, ok := got.([]any)
		if !ok {
			return []string{fmt.Sprintf("%s: want an array, got %T", path, got)}
		}
		if len(g) != len(w) {
			return []string{fmt.Sprintf("%s: want %d elements, got %d", path, len(w), len(g))}
		}
		var out []string
		for i := range w {
			out = append(out, changed(fmt.Sprintf("%s[%d]", path, i), w[i], g[i])...)
		}
		return out

	default:
		if reflect.DeepEqual(want, got) || sameInstant(want, got) {
			return nil
		}
		return []string{fmt.Sprintf("%s: want %v, got %v", path, want, got)}
	}
}

// sameInstant reports whether a and b are timestamps for the same moment. The
// API writes "+00:00" where Go writes "Z", so the text differs but the time
// does not.
func sameInstant(a, b any) bool {
	as, ok1 := a.(string)
	bs, ok2 := b.(string)
	if !ok1 || !ok2 {
		return false
	}
	at, err1 := time.Parse(time.RFC3339Nano, as)
	bt, err2 := time.Parse(time.RFC3339Nano, bs)
	return err1 == nil && err2 == nil && at.Equal(bt)
}

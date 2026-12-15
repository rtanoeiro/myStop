package models

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"sort"
	"testing"
	"time"
)

// All test data is in testdata/, taken from the PTV Swagger page
// (https://timetableapi.ptv.vic.gov.au/swagger/ui/index):
//
//   - <Type>.example.json is the page's "Example Value" for that type. The
//     values are placeholders ("string", 0, true).
//   - Every other file is a real response body from the page's "Try it out".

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

func checkStatus(t *testing.T, got *Status) {
	t.Helper()
	if got == nil || got.Version != "3.0" || got.Health != 1 {
		t.Errorf("status = %+v, want version 3.0 and health 1", got)
	}
}

func TestDecodeRoutes(t *testing.T) {
	var got RoutesResponse
	decodeFile(t, "RoutesResponse.all-routes.json", &got)

	if len(got.Routes) != 800 {
		t.Fatalf("decoded %d routes, want 800", len(got.Routes))
	}

	// a train line, which has no route number
	alamein := got.Routes[0]
	if alamein.RouteID != 1 || alamein.RouteName != "Alamein" || alamein.RouteType != 0 ||
		alamein.RouteNumber != "" || alamein.RouteGTFSID != "2-ALM" {
		t.Errorf("first route = %+v", alamein)
	}
	if s := alamein.RouteServiceStatus; s == nil || s.Description != "Good Service" {
		t.Errorf("first route's service status = %+v, want Good Service", s)
	} else {
		// the API sends "2026-12-15T00:24:53.6537462+00:00"
		want := time.Date(2026, 12, 15, 0, 24, 53, 653746200, time.UTC)
		if s.Timestamp == nil || !s.Timestamp.Equal(want) {
			t.Errorf("first route's status timestamp = %v, want %v", s.Timestamp, want)
		}
	}

	// a tram route, which does have a route number
	i := slices.IndexFunc(got.Routes, func(r RouteWithStatus) bool { return r.RouteID == 721 })
	if i < 0 {
		t.Fatal("route 721 not decoded")
	}
	if tram := got.Routes[i]; tram.RouteType != 1 || tram.RouteNumber != "1" ||
		tram.RouteName != "East Coburg - South Melbourne Beach" || tram.RouteGTFSID != "3-001" {
		t.Errorf("route 721 = %+v", tram)
	}

	checkStatus(t, got.Status)
}

func TestDecodeRoute(t *testing.T) {
	var got RouteResponse
	decodeFile(t, "RouteResponse.route-1.json", &got)

	r := got.Route
	if r == nil {
		t.Fatal("route is nil")
	}
	if r.RouteID != 1 || r.RouteName != "Alamein" || r.RouteType != 0 || r.RouteGTFSID != "2-ALM" {
		t.Errorf("route = %+v", *r)
	}
	want := time.Date(2026, 12, 15, 0, 22, 45, 530822500, time.UTC)
	if s := r.RouteServiceStatus; s == nil || s.Timestamp == nil || !s.Timestamp.Equal(want) {
		t.Errorf("service status = %+v, want timestamp %v", s, want)
	}
	checkStatus(t, got.Status)
}

func TestDecodeRouteTypes(t *testing.T) {
	var got RouteTypesResponse
	decodeFile(t, "RouteTypesResponse.all.json", &got)

	want := []RouteType{
		{RouteTypeName: "Train", RouteType: 0},
		{RouteTypeName: "Tram", RouteType: 1},
		{RouteTypeName: "Bus", RouteType: 2},
		{RouteTypeName: "Vline", RouteType: 3},
		{RouteTypeName: "Night Bus", RouteType: 4},
	}
	if !slices.Equal(got.RouteTypes, want) {
		t.Errorf("route types = %+v, want %+v", got.RouteTypes, want)
	}
	checkStatus(t, got.Status)
}

func TestDecodeError(t *testing.T) {
	var got ErrorResponse
	decodeFile(t, "ErrorResponse.invalid-stop-400.json", &got)

	if want := "Invalid stop_id: 1 for route_type tram"; got.Message != want {
		t.Errorf("message = %q, want %q", got.Message, want)
	}
	checkStatus(t, got.Status)
}

func TestDecodeStopsOnRoute(t *testing.T) {
	var got StopsOnRouteResponse
	decodeFile(t, "StopsOnRouteResponse.route-1-train.json", &got)

	if len(got.Stops) != 18 {
		t.Fatalf("decoded %d stops, want 18", len(got.Stops))
	}

	first := got.Stops[0]
	if first.StopID != 1002 || first.StopName != "Alamein Station" || first.StopSuburb != "Ashburton" ||
		first.RouteType != 0 || first.StopLatitude != -37.8683167 || first.StopLongitude != 145.079666 {
		t.Errorf("first stop = %+v", first)
	}
	if tk := first.StopTicket; tk == nil || tk.Zone != "Zone 1" || !tk.TicketMachine || tk.TicketChecks ||
		tk.IsFreeFareZone || tk.VlineReservation || !slices.Equal(tk.TicketZones, []int{1}) {
		t.Errorf("first stop's ticket = %+v", tk)
	}

	// the only stop on this line that takes V/Line reservations
	i := slices.IndexFunc(got.Stops, func(s StopOnRoute) bool { return s.StopID == 1181 })
	if i < 0 {
		t.Fatal("stop 1181 not decoded")
	}
	if sc := got.Stops[i]; sc.StopName != "Southern Cross Station" || sc.StopTicket == nil || !sc.StopTicket.VlineReservation {
		t.Errorf("stop 1181 = %+v, ticket %+v", sc, sc.StopTicket)
	}

	// this response has no disruptions, geopath or request URLs
	if len(got.Disruptions) != 0 || len(got.Geopath) != 0 || len(got.RequestURL) != 0 {
		t.Errorf("want empty disruptions, geopath and RequestUrl, got %d, %d and %d",
			len(got.Disruptions), len(got.Geopath), len(got.RequestURL))
	}
	checkStatus(t, got.Status)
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

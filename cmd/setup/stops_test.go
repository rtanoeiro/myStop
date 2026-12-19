package main

import (
	"myStop/cmd/internal/database"
	"myStop/cmd/internal/models"
	"slices"
	"testing"
)

func TestGetStopsUpdateCommands(t *testing.T) {
	flinders := models.StopOnRoute{
		StopID: 1071, StopLatitude: -37.818306, StopLongitude: 144.966965,
		RouteType: 0, StopName: "Flinders Street", StopSuburb: "Melbourne City",
	}
	flindersInDB := database.Stop{
		ID: 1071, StopLat: -37.818306, StopLong: 144.966965,
		RouteTypeID: 0, Name: "Flinders Street", Suburb: "Melbourne City",
	}
	oldInDB := database.Stop{ID: 9, StopLat: -37.8, StopLong: 144.9, RouteTypeID: 0, Name: "Old", Suburb: "Nowhere"}

	insertFlinders := "INSERT INTO stops (id, stop_lat, stop_long, route_type_id, name, suburb) VALUES (1071, -37.818306, 144.966965, 0, 'Flinders Street', 'Melbourne City');"
	updateFlinders := "UPDATE stops SET stop_lat = -37.818306, stop_long = 144.966965, route_type_id = 0, name = 'Flinders Street', suburb = 'Melbourne City' WHERE id = 1071;"

	withName := func(s database.Stop, name string) database.Stop { s.Name = name; return s }
	withSuburb := func(s database.Stop, suburb string) database.Stop { s.Suburb = suburb; return s }

	tests := []struct {
		name string
		api  []models.StopOnRoute
		db   []database.Stop
		want []string
	}{
		{
			name: "unchanged",
			api:  []models.StopOnRoute{flinders},
			db:   []database.Stop{flindersInDB},
			want: []string{},
		},
		{
			name: "new in API is inserted",
			api:  []models.StopOnRoute{flinders},
			want: []string{insertFlinders},
		},
		{
			name: "missing from API is deleted",
			db:   []database.Stop{oldInDB},
			want: []string{"DELETE FROM stops WHERE id = 9;"},
		},
		{
			name: "new name is updated",
			api:  []models.StopOnRoute{flinders},
			db:   []database.Stop{withName(flindersInDB, "Flinders St")},
			want: []string{updateFlinders},
		},
		{
			name: "new suburb is updated",
			api:  []models.StopOnRoute{flinders},
			db:   []database.Stop{withSuburb(flindersInDB, "Southbank")},
			want: []string{updateFlinders},
		},
		{
			name: "quotes in names are escaped",
			api:  []models.StopOnRoute{{StopID: 2, StopLatitude: -37.5, StopLongitude: 145.25, RouteType: 1, StopName: "O'Shanassy St", StopSuburb: "St Kilda"}},
			want: []string{"INSERT INTO stops (id, stop_lat, stop_long, route_type_id, name, suburb) VALUES (2, -37.500000, 145.250000, 1, 'O''Shanassy St', 'St Kilda');"},
		},
		{
			name: "all together, in order",
			api: []models.StopOnRoute{
				flinders,
				{StopID: 1181, StopLatitude: -37.818333, StopLongitude: 144.952515, RouteType: 0, StopName: "Southern Cross", StopSuburb: "Melbourne City"},
			},
			db: []database.Stop{oldInDB, withName(flindersInDB, "Flinders St")},
			want: []string{
				"INSERT INTO stops (id, stop_lat, stop_long, route_type_id, name, suburb) VALUES (1181, -37.818333, 144.952515, 0, 'Southern Cross', 'Melbourne City');",
				updateFlinders,
				"DELETE FROM stops WHERE id = 9;",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := GetStopsUpdateCommands(models.StopsOnRouteResponse{Stops: tt.api}, tt.db)
			if !slices.Equal(got, tt.want) {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

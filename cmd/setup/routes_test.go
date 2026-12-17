package main

import (
	"myStop/cmd/internal/database"
	"myStop/cmd/internal/models"
	"slices"
	"testing"
)

func TestGetRoutesUpdateCommands(t *testing.T) {
	apiRoute := models.RouteWithStatus{RouteID: 1, RouteType: 1, RouteName: "St Kilda", RouteNumber: "96"}

	tests := []struct {
		name string
		api  []models.RouteWithStatus
		db   []database.Route
		want []string
	}{
		{
			name: "unchanged",
			api:  []models.RouteWithStatus{apiRoute},
			db:   []database.Route{{ID: 1, RouteTypeID: 1, Name: "St Kilda", RouteNumber: "96"}},
			want: []string{},
		},
		{
			name: "new in API is inserted",
			api:  []models.RouteWithStatus{apiRoute},
			want: []string{"INSERT INTO routes (id, route_type_id, name, route_number) VALUES (1, 1, 'St Kilda', '96');"},
		},
		{
			name: "missing from API is deleted",
			db:   []database.Route{{ID: 9, RouteTypeID: 1, Name: "Old", RouteNumber: "9"}},
			want: []string{"DELETE FROM routes WHERE id = 9;"},
		},
		{
			name: "new name is updated",
			api:  []models.RouteWithStatus{apiRoute},
			db:   []database.Route{{ID: 1, RouteTypeID: 1, Name: "Old", RouteNumber: "96"}},
			want: []string{"UPDATE routes SET route_type_id = 1, name = 'St Kilda', route_number = '96' WHERE id = 1;"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := GetRoutesUpdateCommands(models.RoutesResponse{Routes: tt.api}, tt.db)
			if !slices.Equal(got, tt.want) {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

package main

import (
	"myStop/cmd/internal/database"
	"myStop/cmd/internal/models"
	"slices"
	"testing"
)

func TestGetRouteTypesUpdateCommands(t *testing.T) {
	tests := []struct {
		name string
		api  []models.RouteType
		db   []database.RouteType
		want []string
	}{
		{
			name: "unchanged",
			api:  []models.RouteType{{RouteType: 0, RouteTypeName: "Train"}, {RouteType: 1, RouteTypeName: "Tram"}},
			db:   []database.RouteType{{ID: 0, Name: "Train"}, {ID: 1, Name: "Tram"}},
			want: []string{},
		},
		{
			name: "new in API is inserted",
			api:  []models.RouteType{{RouteType: 1, RouteTypeName: "Tram"}},
			db:   []database.RouteType{},
			want: []string{"INSERT INTO route_types (id, name) VALUES (1, 'Tram');"},
		},
		{
			name: "missing from API is deleted",
			api:  []models.RouteType{},
			db:   []database.RouteType{{ID: 9, Name: "Ferry"}},
			want: []string{"DELETE FROM route_types WHERE id = 9;"},
		},
		{
			name: "renamed is updated",
			api:  []models.RouteType{{RouteType: 3, RouteTypeName: "V/Line"}},
			db:   []database.RouteType{{ID: 3, Name: "Vline"}},
			want: []string{"UPDATE route_types SET name = 'V/Line' WHERE id = 3;"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := GetRouteTypesUpdateCommands(models.RouteTypesResponse{RouteTypes: tt.api}, tt.db)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if !slices.Equal(got, tt.want) {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestCreateCommandsRejectsUnknownType(t *testing.T) {
	_, err := createCommands([]Statement{{Type: "banana"}})
	if err == nil {
		t.Error("got no error, want one")
	}
}

func TestMergeStatements(t *testing.T) {
	inserts := []Statement{{Type: statementInsert}}
	updates := []Statement{{Type: statementUpdate}}
	deletes := []Statement{{Type: statementDelete}}

	got := mergeStatements(inserts, updates, deletes)

	want := []Statement{{Type: statementInsert}, {Type: statementUpdate}, {Type: statementDelete}}
	if !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestQuote(t *testing.T) {
	got := quote("O'Bus")
	want := "'O''Bus'"
	if got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}

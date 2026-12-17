package main

import (
	"fmt"
	"log/slog"
	"myStop/cmd/internal/database"
	"myStop/cmd/internal/models"
	"slices"
	"strings"
)

// every day this script runs, the goal is to update route types received from the api
// into our internal database this function will look for all possible cases (insert/update/delete)
// by comparing results from database with the results from the api response
func GetRouteTypesUpdateCommands(apiRouteTypes models.RouteTypesResponse, existingRouteTypes []database.RouteType) []string {
	existingByID := map[int32]database.RouteType{}
	for _, routeType := range existingRouteTypes {
		existingByID[routeType.ID] = routeType
	}

	inserts := []string{}
	updates := []string{}
	inAPI := map[int32]bool{}

	for _, apiRouteType := range apiRouteTypes.RouteTypes {
		routeType := toDatabaseRouteType(apiRouteType)
		inAPI[routeType.ID] = true

		existing, found := existingByID[routeType.ID]
		if !found {
			inserts = append(inserts, createInsertCommand(routeType))
		} else if routeType != existing {
			updates = append(updates, createUpdateCommand(routeType))
		}
	}

	deletes := []string{}

	for _, routeType := range existingRouteTypes {
		if !inAPI[routeType.ID] {
			deletes = append(deletes, createDeleteCommand(routeType))
		}
	}

	commands := slices.Concat(inserts, updates, deletes)
	slog.Info("compared route types",
		"api", len(apiRouteTypes.RouteTypes),
		"database", len(existingRouteTypes),
		"commands", len(commands))

	return commands
}

// toDatabaseRouteType converts an API route type to the type the route_types
// table uses, so both sides can be compared directly.
func toDatabaseRouteType(routeType models.RouteType) database.RouteType {
	return database.RouteType{
		ID:   int32(routeType.RouteType),
		Name: routeType.RouteTypeName,
	}
}

func createInsertCommand(routeType database.RouteType) string {
	return fmt.Sprintf("INSERT INTO route_types (id, name) VALUES (%d, %s);", routeType.ID, quote(routeType.Name))
}

func createUpdateCommand(routeType database.RouteType) string {
	return fmt.Sprintf("UPDATE route_types SET name = %s WHERE id = %d;", quote(routeType.Name), routeType.ID)
}

func createDeleteCommand(routeType database.RouteType) string {
	return fmt.Sprintf("DELETE FROM route_types WHERE id = %d;", routeType.ID)
}

// quote turns s into an SQL text value, doubling any apostrophes.
func quote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", "''") + "'"
}

package main

import (
	"fmt"
	"log/slog"
	"myStop/cmd/internal/database"
	"myStop/cmd/internal/models"
	"myStop/cmd/internal/ptv"
	"slices"
)

const routesEndpoint = "/v3/routes"

// getRoutes gets every route, for all transport types, from the PTV API.
func getRoutes(setup *Setup) (models.RoutesResponse, error) {
	return ptv.Get[models.RoutesResponse](routesEndpoint, setup.config)
}

// GetRoutesUpdateCommands compares the routes from the API with the ones in the
// database, and returns the SQL commands that make the database match the API.
func GetRoutesUpdateCommands(apiRoutes models.RoutesResponse, existingRoutes []database.Route) []string {
	existingByID := map[int32]database.Route{}
	for _, route := range existingRoutes {
		existingByID[route.ID] = route
	}

	inserts := []string{}
	updates := []string{}
	inAPI := map[int32]bool{}
	for _, apiRoute := range apiRoutes.Routes {
		route := toDatabaseRoute(apiRoute)
		inAPI[route.ID] = true

		existing, found := existingByID[route.ID]
		if !found {
			inserts = append(inserts, createRouteInsertCommand(route))
		} else if route != existing {
			updates = append(updates, createRouteUpdateCommand(route))
		}
	}

	deletes := []string{}
	for _, route := range existingRoutes {
		if !inAPI[route.ID] {
			deletes = append(deletes, createRouteDeleteCommand(route))
		}
	}

	slog.Info("compared routes",
		"api", len(apiRoutes.Routes),
		"database", len(existingRoutes),
		"inserts", len(inserts),
		"updates", len(updates),
		"deletes", len(deletes))

	return slices.Concat(inserts, updates, deletes)
}

// toDatabaseRoute keeps only the API fields that the routes table stores, so
// both sides have the same type and can be compared directly.
func toDatabaseRoute(route models.RouteWithStatus) database.Route {
	return database.Route{
		ID:          int32(route.RouteID),
		RouteTypeID: int32(route.RouteType),
		Name:        route.RouteName,
		RouteNumber: route.RouteNumber,
	}
}

func createRouteInsertCommand(route database.Route) string {
	return fmt.Sprintf("INSERT INTO routes (id, route_type_id, name, route_number) VALUES (%d, %d, %s, %s);",
		route.ID, route.RouteTypeID, quote(route.Name), quote(route.RouteNumber))
}

func createRouteUpdateCommand(route database.Route) string {
	return fmt.Sprintf("UPDATE routes SET route_type_id = %d, name = %s, route_number = %s WHERE id = %d;",
		route.RouteTypeID, quote(route.Name), quote(route.RouteNumber), route.ID)
}

func createRouteDeleteCommand(route database.Route) string {
	return fmt.Sprintf("DELETE FROM routes WHERE id = %d;", route.ID)
}

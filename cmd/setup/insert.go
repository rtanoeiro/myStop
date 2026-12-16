package main

import (
	"context"
	"fmt"
	"myStop/cmd/internal/models"
	"strings"
)

// Every day, when getting data from the PTV API, it's possible to have network errors
// To prevent automatic updates of the base data in the database
// We compare results with what's already available in the databse
// This will create INSERT/DELETE commands, and if they are really valid
// Then a human runs these commands
func (setup *Setup) CompareRouteTypes(routeTypes models.RouteTypesResponse) []string {
	existingRouteTypes, _ := setup.db.ListRouteTypes(context.Background())

	insert := []models.RouteType{}
	for _, route := range routeTypes.RouteTypes {
		found := false
		for _, existingRoute := range existingRouteTypes {
			if route.RouteTypeName == existingRoute.Name && route.RouteType == int(existingRoute.ID) {
				found = true
				continue
			}
		}

		// if the route is not found, then it should go into the insert list
		if !found {
			insert = append(insert,
				models.RouteType{
					RouteTypeName: route.RouteTypeName,
					RouteType:     route.RouteType,
				},
			)
			continue
		}
	}

	statements := []string{}
	for _, route := range insert {
		name := strings.ReplaceAll(route.RouteTypeName, "'", "''")
		insertStmt := fmt.Sprintf("INSERT INTO route_types (id, name) VALUES (%d, '%s');\n", route.RouteType, name)
		statements = append(statements, insertStmt)
	}

	return statements
}

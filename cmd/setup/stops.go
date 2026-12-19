package main

import (
	"fmt"
	"myStop/cmd/internal/database"
	"myStop/cmd/internal/models"
	"myStop/cmd/internal/ptv"
	"slices"
)

const stopsEndpoint = "/v3/stops/route/{route_id}/route_type/{route_type}"

// getRoutes gets every route, for all transport types, from the PTV API.
func getStops(setup *Setup) (models.StopsOnRouteResponse, error) {
	return ptv.Get[models.StopsOnRouteResponse](stopsEndpoint, setup.config)
}

// GetRoutesUpdateCommands compares the routes from the API with the ones in the
// database, and returns the SQL commands that make the database match the API.
func GetStopsUpdateCommands(apiStops models.StopsOnRouteResponse, existingStops []database.Stop) []string {
	existingStopsByID := map[int32]database.Stop{}
	for _, stop := range existingStops {
		existingStopsByID[stop.ID] = stop
	}

	inserts := []string{}
	updates := []string{}
	inAPI := map[int32]bool{}
	for _, stop := range apiStops.Stops {
		databaseStop := toDatabaseStop(stop)
		inAPI[int32(stop.StopID)] = true
		existingStop, found := existingStopsByID[int32(stop.StopID)]

		if !found {
			inserts = append(inserts, createStopInsertCommand(databaseStop))
		} else if databaseStop.Name != existingStop.Name || databaseStop.Suburb != existingStop.Suburb {
			updates = append(updates, createStopUpdateCommand(databaseStop))
		}
	}

	deletes := []string{}
	for _, stop := range existingStops {
		if !inAPI[stop.ID] {
			deletes = append(deletes, createStopDeleteCommand(stop))
		}
	}

	return slices.Concat(inserts, updates, deletes)
}

func toDatabaseStop(stop models.StopOnRoute) database.Stop {
	return database.Stop{
		ID:          int32(stop.StopID),
		StopLat:     float32(stop.StopLatitude),
		StopLong:    float32(stop.StopLongitude),
		RouteTypeID: int32(stop.RouteType),
		Name:        stop.StopName,
		Suburb:      stop.StopSuburb,
	}
}

func createStopInsertCommand(stop database.Stop) string {
	return fmt.Sprintf("INSERT INTO stops (id, stop_lat, stop_long, route_type_id, name, suburb) VALUES (%d, %f, %f, %d, %s, %s);",
		stop.ID, stop.StopLat, stop.StopLong, stop.RouteTypeID, quote(stop.Name), quote(stop.Suburb))
}

func createStopUpdateCommand(stop database.Stop) string {
	return fmt.Sprintf("UPDATE stops SET stop_lat = %f, stop_long = %f, route_type_id = %d, name = %s, route_number = %s WHERE id = %d;",
		stop.StopLat, stop.StopLong, stop.RouteTypeID, quote(stop.Name), quote(stop.Suburb), stop.ID)
}

func createStopDeleteCommand(stop database.Stop) string {
	return fmt.Sprintf("DELETE FROM stops WHERE id = %d;", stop.ID)
}

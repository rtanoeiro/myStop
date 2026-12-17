package main

import (
	"fmt"
	"log/slog"
	"myStop/cmd/internal/database"
	"myStop/cmd/internal/models"
	"slices"
	"strings"
)

type statementType string

const (
	statementInsert statementType = "INSERT"
	statementUpdate statementType = "UPDATE"
	statementDelete statementType = "DELETE"
)

type Statement struct {
	Type         statementType
	Route        models.RouteType
	UpdatedRoute models.RouteType
}

// every day this script runs, the goal is to update route types received from the api
// into our internal database this function will look for all possible cases (insert/update/delete)
// by comparing results from database with the results from the api response
func GetRouteTypesUpdateCommands(apiRouteTypes models.RouteTypesResponse, existingRouteTypes []database.RouteType) ([]string, error) {
	inserts := insertStatements(existingRouteTypes, apiRouteTypes)
	deletes := deleteStatements(existingRouteTypes, apiRouteTypes)
	updates := updateStatements(existingRouteTypes, apiRouteTypes)
	finalStatements := mergeStatements(inserts, updates, deletes)
	commands, err := createCommands(finalStatements)
	if err != nil {
		return nil, err
	}
	slog.Info("compared route types",
		"api", len(apiRouteTypes.RouteTypes),
		"database", len(existingRouteTypes),
		"commands", len(inserts))

	return commands, nil
}

// create delete statements based on if an route from the api (PTV API)
// is NOT found inside internal database
func insertStatements(existingRouteTypes []database.RouteType, apiRoutes models.RouteTypesResponse) []Statement {
	inserts := []Statement{}

	for _, apiRouteType := range apiRoutes.RouteTypes {
		found := false
		for _, existingRouteType := range existingRouteTypes {
			if apiRouteType.RouteType == int(existingRouteType.ID) {
				found = true
				break
			}
		}

		if !found {
			inserts = append(inserts,
				Statement{
					Type: statementInsert,
					Route: models.RouteType{
						RouteTypeName: apiRouteType.RouteTypeName,
						RouteType:     apiRouteType.RouteType,
					},
				},
			)
		}
	}
	return inserts
}

// create update statements based on if an existing route (already in internal db)
// is found from the response api, but with a different name
func updateStatements(existingRouteTypes []database.RouteType, apiRoutes models.RouteTypesResponse) []Statement {
	updates := []Statement{}

	for _, apiRouteType := range apiRoutes.RouteTypes {
		for _, existingRouteType := range existingRouteTypes {
			if apiRouteType.RouteType == int(existingRouteType.ID) {
				// when they match in ID, but not in name, update
				if apiRouteType.RouteTypeName != existingRouteType.Name {
					updateStmt := Statement{
						Type: statementUpdate,
						// existing route that needs update
						Route: models.RouteType{
							RouteType:     int(existingRouteType.ID),
							RouteTypeName: existingRouteType.Name,
						},
						// new route from api
						UpdatedRoute: models.RouteType{
							RouteType:     apiRouteType.RouteType,
							RouteTypeName: apiRouteType.RouteTypeName,
						},
					}
					updates = append(updates, updateStmt)
				}
				break
			}
		}

	}

	return updates
}

// create delete statements based on if an route from the api (PTV API)
// is found inside internal database, but was not received from API
func deleteStatements(existingRouteTypes []database.RouteType, apiRoutes models.RouteTypesResponse) []Statement {
	deletes := []Statement{}

	for _, existingRouteType := range existingRouteTypes {
		found := false
		for _, apiRouteType := range apiRoutes.RouteTypes {
			if apiRouteType.RouteType == int(existingRouteType.ID) {
				found = true
				break
			}
		}

		if !found {
			deletes = append(deletes,
				Statement{
					Type: statementDelete,
					Route: models.RouteType{
						RouteTypeName: existingRouteType.Name,
						RouteType:     int(existingRouteType.ID),
					},
				},
			)
		}
	}

	return deletes
}

// merge all statements inside a list. with an extra attribute for insert/update/delete
// so downstream functions can build real statements from it
func mergeStatements(inserts, updates, deletes []Statement) []Statement {
	return slices.Concat(inserts, updates, deletes)
}

func createCommands(statements []Statement) ([]string, error) {
	commands := make([]string, 0, len(statements))

	for _, stmt := range statements {
		switch stmt.Type {
		case statementInsert:
			commands = append(commands, createInsertCommand(stmt.Route))
		case statementUpdate:
			commands = append(commands, createUpdateCommand(stmt.Route, stmt.UpdatedRoute))
		case statementDelete:
			commands = append(commands, createDeleteCommand(stmt.Route))
		default:
			return nil, fmt.Errorf("unknown statement type %q", stmt.Type)
		}
	}

	return commands, nil
}

func createInsertCommand(route models.RouteType) string {
	return fmt.Sprintf("INSERT INTO route_types (id, name) VALUES (%d, %s);", route.RouteType, quote(route.RouteTypeName))
}

func createUpdateCommand(oldRoute models.RouteType, newRoute models.RouteType) string {
	return fmt.Sprintf("UPDATE route_types SET name = %s WHERE id = %d;", quote(newRoute.RouteTypeName), oldRoute.RouteType)
}

func createDeleteCommand(route models.RouteType) string {
	return fmt.Sprintf("DELETE FROM route_types WHERE id = %d;", route.RouteType)
}

// quote turns s into an SQL text value, doubling any apostrophes.
func quote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", "''") + "'"
}

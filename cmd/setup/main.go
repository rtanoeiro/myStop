package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"myStop/cmd/internal/config"
	"myStop/cmd/internal/database"
	"myStop/cmd/internal/models"
	"myStop/cmd/internal/ptv"
	"os"
	"slices"

	"github.com/joho/godotenv"
)

const routeTypesEndpoint = "/v3/route_types"

type Setup struct {
	config *config.Config
	db     *database.Database
}

func NewSetup() (*Setup, error) {
	config := config.New(os.Getenv("PORT"), os.Getenv("DATABASE_URL"))
	database, err := database.Connect(context.Background(), os.Getenv("DATABASE_URL"))
	if err != nil {
		return nil, err
	}
	return &Setup{
		config: config,
		db:     database,
	}, nil
}

func main() {
	if err := run(); err != nil {
		slog.Error("setup failed", "error", err)
		os.Exit(1)
	}
}

func run() error {
	err := godotenv.Load()
	if err != nil {
		return fmt.Errorf("load .env: %w", err)
	}

	setup, err := NewSetup()
	if err != nil {
		return fmt.Errorf("create setup: %w", err)
	}

	defer setup.db.Close()

	// ----- STEP 1: GET Route Types (Tram, Train, etc) -----
	apiRouteTypes, err := getRouteTypes(setup)
	if err != nil {
		return fmt.Errorf("get route types from PTV: %w", err)
	}
	if len(apiRouteTypes.RouteTypes) == 0 {
		return errors.New("empty api routes returned, likely an error, aborting run")
	}
	existingRouteTypes, err := setup.db.ListRouteTypes(context.Background())
	if err != nil {
		return fmt.Errorf("list existing route types: %w", err)
	}

	routeTypeCommands := GetRouteTypesUpdateCommands(apiRouteTypes, existingRouteTypes)

	// ----- STEP 2: GET Routes (Tram 1, Tram 6, Train Upfield, etc.) -----
	apiRoutes, err := getRoutes(setup)
	if err != nil {
		return fmt.Errorf("get routes from PTV: %w", err)
	}
	if len(apiRoutes.Routes) == 0 {
		return errors.New("PTV returned 0 routes, likely an error, aborting run")
	}
	existingRoutes, err := setup.db.ListRoutes(context.Background())
	if err != nil {
		return fmt.Errorf("list existing routes: %w", err)
	}
	routeCommands := GetRoutesUpdateCommands(apiRoutes, existingRoutes)

	// ----- STEP 3: GET Stops for each Route (Stop 1 for Train 1, Stop 2 for Train 2, etc...) -----

	// Prints only after all calls worked.
	for _, cmd := range slices.Concat(routeTypeCommands, routeCommands) {
		fmt.Print(cmd)
		fmt.Print("\n")
	}

	return nil
}

// /v3/route_types endpoing contains all possible transport methods
// shown in the app
func getRouteTypes(setup *Setup) (models.RouteTypesResponse, error) {
	routeTypes, err := ptv.Get[models.RouteTypesResponse](routeTypesEndpoint, setup.config)
	if err != nil {
		return routeTypes, err
	}
	return routeTypes, nil
}

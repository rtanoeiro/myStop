package main

import (
	"context"
	"fmt"
	"log/slog"
	"myStop/cmd/internal/config"
	"myStop/cmd/internal/database"
	"myStop/cmd/internal/models"
	"myStop/cmd/internal/ptv"
	"os"

	"github.com/joho/godotenv"
)

const ROUTE_TYPES = "/v3/route_types"

type Setup struct {
	config *config.Config
	db     *database.Database
}

func NewSetup() *Setup {
	config := config.New(os.Getenv("PORT"), os.Getenv("DATABASE_URL"))
	database, err := database.Connect(context.Background(), os.Getenv("DATABASE_URL"))
	if err != nil {
		slog.Error("failed to create database connection", "error", err)
		return nil
	}
	return &Setup{
		config: config,
		db:     database,
	}
}

func main() {
	errEnv := godotenv.Load()
	if errEnv != nil {
		slog.Error("failed to load environment variables, quitting")
		return
	}

	setup := NewSetup()
	if setup == nil {
		slog.Error("failed to setup job to fill/check database")
		return
	}
	routeTypes, errRoutes := getRouteTypes(setup)
	if errRoutes != nil {
		slog.Error("failed to get route types", "error", errRoutes)
		return
	}
	if len(routeTypes.RouteTypes) == 0 {
		slog.Error("got 0 route types, not running checks with current database")
		return
	}
	insertCommands := setup.CompareRouteTypes(routeTypes)

	for _, cmd := range insertCommands {
		fmt.Print(cmd)
	}
}

// /v3/route_types endpoing contains all possible transport methods
// shown in the app
func getRouteTypes(setup *Setup) (models.RouteTypesResponse, error) {
	routeTypes, errRoutes := ptv.Get[models.RouteTypesResponse](ROUTE_TYPES, setup.config)
	if errRoutes != nil {
		slog.Error("failed to get route types on daily job")
		return routeTypes, nil
	}
	return routeTypes, nil
}

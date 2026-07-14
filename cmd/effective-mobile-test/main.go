package main

import (
	"log/slog"

	config "effective-mobile-test/internal/config"
	"effective-mobile-test/internal/database"
	"effective-mobile-test/internal/endpoints"
	"effective-mobile-test/internal/services/subscription"
)

func main() {
	slog.Info("App started")
	config := config.MustCreate()
	db := database.CreateDatabase(*config)
	subscription.Init(db)
	endpoints.Init(*config)
}

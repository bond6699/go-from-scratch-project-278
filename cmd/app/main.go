package main

import (
	"os"

	"app/config"
	"app/database"
	"app/handlers"
	"app/logger"
	"app/middleware"
	"app/routes"
	"github.com/gin-gonic/gin"
)

func run() error {
	logger := logger.Setup()

	cfg, err := config.Load(logger)
	if err != nil {
		return err
	}

	db, err := database.Connect(cfg.DatabaseURL, logger)
	if err != nil {
		return err
	}
	defer db.Pool.Close()

	app := gin.New()
	middleware.Setup(app)

	if cfg.SentryDSN != "" {
		middleware.SentrySetup(app, cfg.SentryDSN, logger)
	}

	h := handlers.New(db.Queries, cfg.DomainURL, logger)

	routes.SetupAPI(app, h)
	routes.SetupPing(app)

	err = app.Run(":8080")
	if err != nil {
		logger.Error("fatal run GIN http server (app.Run)", "error", err.Error())
		return err
	}

	return nil
}

func main() {
	err := run()
	if err != nil {
		os.Exit(1)
	}
}

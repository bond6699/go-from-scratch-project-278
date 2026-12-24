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
	logger.Init()
	cfg, err := config.Load()
	if err != nil {
		logger.Log.Error("fatal loading .env config", "error", err.Error())
		return err
	}
	logger.Log.Info("Succes loading .env config")

	db, err := database.Connect(cfg.DatabaseURL)

	if err != nil {
		logger.Log.Error("fatal connect to database", "error", err.Error())
		return err
	}

	defer db.Pool.Close()

	logger.Log.Info("Succes connect database")

	app := gin.New()
	middleware.Setup(app)

	if cfg.SentryDSN != "" {
		middleware.SentrySetup(app, *cfg)
	}

	h := handlers.New(db.Queries, cfg)
	routes.SetupAPI(app, h)
	routes.SetupPing(app)

	err = app.Run(":8080")
	if err != nil {
		logger.Log.Error("fatal run GIN http server (app.Run)", "error", err.Error())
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

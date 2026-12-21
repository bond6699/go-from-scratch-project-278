package main

import (
	"fmt"

	"app/config"
	"app/database"
	"app/handlers"
	"app/logger"
	"app/middleware"
	"app/routes"
	"github.com/gin-gonic/gin"
)

func main() {
	logger.Init()
	cfg, err := config.Load()
	if err != nil {
		logger.Log.Error(fmt.Sprint("Fatal loading .env config: %w", err))
		return
	}
	logger.Log.Info("Succes loading .env config")

	db, err := database.Connect(cfg.DatabaseURL)

	if err != nil {
		logger.Log.Error(fmt.Sprint("Fatal connect to database: %w", err))
		return
	}

	defer db.Pool.Close()

	logger.Log.Info("Succes connect database")

	app := gin.Default()

	middleware.Setup(app)
	middleware.SentrySetup(app, *cfg)

	h := handlers.New(db.Queries, cfg)
	routes.Setup(app, h)

	_ = app.Run(":8080")
}

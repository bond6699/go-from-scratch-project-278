package main

import (
	"fmt"

	"app/config"
	"app/logger"
	"app/middleware"
	"app/routes"
	"github.com/gin-gonic/gin"
)

func main() {
	logger.Init()
	app := gin.Default()

	cfg, err := config.Load()
	if err != nil {
		logger.Log.Error(fmt.Sprintf("Fatal load config: %v", err))
		return
	}

	middleware.Setup(app)
	middleware.SentrySetup(app, *cfg)
	routes.Setup(app)

	_ = app.Run(":8080")
}

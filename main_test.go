package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"app/config"
	"app/database"
	"app/handlers"
	"app/routes"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func TestPingRoute(t *testing.T) {
	cfg, err := config.Load()
	if err != nil {
		assert.Fail(t, fmt.Sprint("Fatal loading .env config: %w", err))
		return
	}

	db, err := database.Connect(cfg.DatabaseURL)
	if err != nil {
		assert.Fail(t, fmt.Sprint("Fatal connect to database: %w", err))
		return
	}

	app := gin.Default()

	h := handlers.New(db.Queries, cfg)
	routes.Setup(app, h)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodGet, "/ping", nil)
	app.ServeHTTP(w, req)

	assert.Equal(t, 200, w.Code)
	assert.Equal(t, "pong", w.Body.String())
}

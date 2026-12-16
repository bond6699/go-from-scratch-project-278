package main

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
)

func setupRouter(router *gin.Engine) {
	router.GET("/ping", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message": "pong33",
		})
	})

	router.GET("/panic", func(_ *gin.Context) {
		panic("test panic")
	})
}

func setupRecoveryMiddleware(router *gin.Engine) {
	router.Use(gin.CustomRecovery(func(c *gin.Context, recovered any) {
		if err, ok := recovered.(string); ok {
			c.String(http.StatusInternalServerError, fmt.Sprintf("error: %v", err))
		}
	}))
}

func main() {
	r := gin.Default()
	r.Use(gin.Logger())

	setupRecoveryMiddleware(r)
	setupRouter(r)

	_ = r.Run("localhost:8080")
}

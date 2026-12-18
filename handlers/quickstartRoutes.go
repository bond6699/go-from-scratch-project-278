package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func GetPing(c *gin.Context) {
	c.String(http.StatusOK, "pong")
}

func GetPanic(_ *gin.Context) {
	panic("test panic")
}

package routes

import (
	"app/handlers"
	"github.com/gin-gonic/gin"
)

func Setup(r *gin.Engine) {
	r.GET("/ping", handlers.GetPing)
	r.GET("panic", handlers.GetPanic)
}

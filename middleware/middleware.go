package middleware

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
)

func Setup(r *gin.Engine) {
	r.Use(gin.Logger())
	r.Use(gin.CustomRecovery(RecoveryMiddleware))
}

func RecoveryMiddleware(c *gin.Context, recovered any) {
	fmt.Fprintf(gin.DefaultErrorWriter,
		"[Recovery] panic recovered: %v\n", recovered)

	c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{
		"code":    "internal_server_error",
		"message": "Internal server error",
	})
}

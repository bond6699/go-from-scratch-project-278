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
	if err, ok := recovered.(string); ok {
		c.String(http.StatusInternalServerError, fmt.Sprintf("error: %v", err))
	}
}

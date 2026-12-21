package routes

import (
	"app/handlers"
	"github.com/gin-gonic/gin"
)

func Setup(r *gin.Engine, h *handlers.Handler) {
	r.GET("/ping", handlers.GetPing)

	r.GET("/api/links", h.GetLinks)
	r.GET("/api/links/:id", h.GetLink)

	r.POST("/api/links", h.CreateLink)

	r.PUT("/api/links/:id", h.UpdateLink)

	r.DELETE("/api/links/:id", h.DeleteLink)
	r.DELETE("/api/links", h.DeleteAllLinks)
}

package handlers

import (
	"errors"
	"fmt"
	"net/http"

	"app/database"
	"app/logger"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgconn"
)

type CreateLinkRequest struct {
	OriginalURL string `json:"original_url" binding:"required,url"`
	ShortName   string `json:"short_name"   binding:"omitempty,alphanum"`
}

func (h *Handler) CreateLink(c *gin.Context) {
	var req CreateLinkRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		logger.Log.Debug("invalid request body (CreateLink)", "error", err)
		c.JSON(reqInvalidBody.code, reqInvalidBody.msg)
		return
	}

	isAutoGenerateShortName := req.ShortName == ""
	attempts := 1

	if isAutoGenerateShortName {
		attempts = maxGenerateShortNameAttempts
	}

	for i := attempts; i > 0; i-- {
		var shortName string

		if isAutoGenerateShortName {
			shortName = generateShortLinkName()
		} else {
			shortName = req.ShortName
		}

		params := database.CreateLinkParams{
			OriginalUrl: req.OriginalURL,
			ShortName:   shortName,
			ShortUrl:    fmt.Sprintf("%s/%s", h.Config.DomainURL, shortName),
		}

		link, err := h.DB.CreateLink(c.Request.Context(), params)
		if err != nil {
			var pgErr *pgconn.PgError
			if errors.As(err, &pgErr) && pgErr.Code == "23505" {
				if isAutoGenerateShortName {
					continue
				}

				c.JSON(reqConflictErr.code, reqConflictErr.msg)
				return
			}

			logger.Log.Error("DATABASE ERROR", "error", err)
			c.JSON(reqInternalError.code, reqInternalError.msg)
			return
		}

		c.JSON(http.StatusCreated, gin.H{"link": link})
		return
	}

	logger.Log.Error("ERROR generateShortLinkName()", "error", "reach limit generate shortName")
	c.JSON(reqInternalError.code, reqInternalError.msg)
}

package handlers

import (
	"errors"
	"fmt"
	"net/http"

	"app/database"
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
		reqInvalidBody := newReqErr(http.StatusBadRequest, "invalid body")
		ok, errMsg := isParseRequestBodyErr(err)
		if ok {
			reqInvalidBody = newReqErr(http.StatusBadRequest, errMsg)
		}

		c.JSON(reqInvalidBody.code, reqInvalidBody.msg)
		return
	}

	isAutoGenerateShortName := req.ShortName == ""
	attempts := 1

	if isAutoGenerateShortName {
		attempts = maxGenerateShortNameAttempts
	}

	for i := attempts; i > 0; i-- {
		shortName := req.ShortName

		if isAutoGenerateShortName {
			generatedShortName, err := generateShortLinkName()
			if err != nil {
				h.Logger.Error("GENERATE SHORTNAME ERROR", "error", err)
				reqGenerateShortNameError := newReqErr(
					http.StatusInternalServerError,
					"fatal generate shortName, try to set manualy",
				)
				c.JSON(reqGenerateShortNameError.code, reqGenerateShortNameError.msg)
			}
			shortName = generatedShortName
		}

		params := database.CreateLinkParams{
			OriginalUrl: req.OriginalURL,
			ShortName:   shortName,
			ShortUrl:    fmt.Sprintf("%s/%s", h.DomainURL, shortName),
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

			h.Logger.Error("DATABASE ERROR", "error", err)
			c.JSON(reqInternalError.code, reqInternalError.msg)
			return
		}

		c.JSON(http.StatusCreated, link)
		return
	}

	h.Logger.Error("ERROR generateShortLinkName()", "error", "reach limit generate shortName")
	c.JSON(reqInternalError.code, reqInternalError.msg)
}

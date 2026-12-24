package handlers

import (
	"errors"
	"net/http"
	"strconv"

	"app/database"
	"app/logger"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
)

func (h *Handler) GetLinks(c *gin.Context) {
	rangeParam := c.Query("range")
	var links []database.Link

	if rangeParam != "" {
		offset, limit, err := parseRangeParams(rangeParam)
		if err != nil {
			reqParsePaginationParamsErr := newReqErr(http.StatusBadRequest, err.Error())
			c.JSON(reqParsePaginationParamsErr.code, reqParsePaginationParamsErr.msg)
			return
		}

		arg := database.GetLinksPageParams{Offset: offset, Limit: limit}

		links, err = h.DB.GetLinksPage(c.Request.Context(), arg)
		if err != nil {
			logger.Log.Error("DATABASE ERROR", "error", err)
			c.JSON(reqInternalError.code, reqInternalError.msg)
			return
		}
	} else {
		var err error
		links, err = h.DB.GetLinks(c.Request.Context())

		if err != nil {
			logger.Log.Error("DATABASE ERROR", "error", err)
			c.JSON(reqInternalError.code, reqInternalError.msg)
			return
		}
	}

	if len(links) == 0 {
		links = []database.Link{}
	}

	c.JSON(http.StatusOK, links)
}

func (h *Handler) GetLink(c *gin.Context) {
	linkID, err := strconv.ParseInt(c.Param("id"), 10, 64)

	if err != nil || linkID <= 0 {
		c.JSON(reqParseLinkIDErr.code, reqParseLinkIDErr.msg)
		return
	}

	link, err := h.DB.GetLink(c.Request.Context(), linkID)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			c.JSON(http.StatusNotFound, reqLinkNotFound.msg)
			return
		}

		logger.Log.Error("DATABASE ERROR", "error", err)
		c.JSON(reqInternalError.code, reqInternalError.msg)
		return
	}

	c.JSON(http.StatusOK, link)
}

func (h *Handler) Redirect(c *gin.Context) {
	linkShortName := c.Param("shortName")

	linkData, err := h.DB.GetLinksByName(c.Request.Context(), linkShortName)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			c.JSON(reqLinkNotFound.code, reqLinkNotFound.msg)
			return
		}

		logger.Log.Error("DATABASE ERROR", "error", err)
		c.JSON(reqInternalError.code, reqInternalError.msg)
		return
	}

	c.Redirect(http.StatusFound, linkData.OriginalUrl)
}

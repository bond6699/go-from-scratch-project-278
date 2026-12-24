package handlers

import (
	"net/http"
	"strconv"

	"app/logger"
	"github.com/gin-gonic/gin"
)

func (h *Handler) DeleteLink(c *gin.Context) {
	linkID, err := strconv.ParseInt(c.Param("id"), 10, 64)

	if err != nil || linkID <= 0 {
		c.JSON(reqParseLinkIDErr.code, reqParseLinkIDErr.msg)
		return
	}

	countDeletedLinks, err := h.DB.DeleteLink(c.Request.Context(), linkID)
	if err != nil {
		logger.Log.Error("DATABASE ERROR", "error", err)
		c.JSON(reqInternalError.code, reqInternalError.msg)
		return
	}

	if countDeletedLinks == 0 {
		c.JSON(reqLinkNotFound.code, reqLinkNotFound.msg)
		return
	}

	c.Status(http.StatusNoContent)
}

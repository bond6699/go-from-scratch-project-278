package handlers

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"app/database"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

type UpdateLinkRequest struct {
	OriginalURL string `json:"original_url" binding:"required,url"`
	ShortName   string `json:"short_name"   binding:"omitempty,alphanum"`
}

func (h *Handler) UpdateLink(c *gin.Context) {
	linkID, err := strconv.ParseInt(c.Param("id"), 10, 64)

	if err != nil || linkID <= 0 {
		c.JSON(reqParseLinkIDErr.code, reqParseLinkIDErr.msg)
		return
	}

	linkData, errGetLink := h.DB.GetLink(c.Request.Context(), linkID)
	if errGetLink != nil {
		if errors.Is(errGetLink, pgx.ErrNoRows) {
			c.JSON(reqLinkNotFound.code, reqLinkNotFound.msg)
			return
		}

		h.Logger.Error("DATABASE ERROR", "error", errGetLink)
		c.JSON(reqInternalError.code, reqInternalError.msg)
		return
	}

	var req UpdateLinkRequest

	if err = c.ShouldBindJSON(&req); err != nil {
		reqInvalidBody := newReqErr(http.StatusBadRequest, "invalid body")
		ok, errMsg := isParseRequestBodyErr(err)
		if ok {
			reqInvalidBody = newReqErr(http.StatusBadRequest, errMsg)
		}

		c.JSON(reqInvalidBody.code, reqInvalidBody.msg)
		return
	}

	if req.ShortName == "" {
		req.ShortName = linkData.ShortName
	}

	params := database.UpdateLinkParams{
		ID:          linkID,
		ShortName:   req.ShortName,
		OriginalUrl: req.OriginalURL,
		ShortUrl:    fmt.Sprintf("%s/%s", h.DomainURL, req.ShortName),
	}

	updateLink, err := h.DB.UpdateLink(c.Request.Context(), params)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			c.JSON(reqLinkNotFound.code, reqLinkNotFound.msg)
			return
		}

		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			c.JSON(reqConflictErr.code, reqConflictErr.msg)
			return
		}

		h.Logger.Error("DATABASE ERROR", "error", err)
		c.JSON(reqInternalError.code, reqInternalError.msg)
		return
	}
	c.JSON(http.StatusOK, updateLink)
}

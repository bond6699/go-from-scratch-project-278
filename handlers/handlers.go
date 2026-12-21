package handlers

import (
	"context"
	"errors"
	"fmt"
	"math/rand/v2"
	"net/http"
	"strconv"
	"strings"

	"app/config"
	"app/database"
	"github.com/gin-gonic/gin"
)

func GetPing(c *gin.Context) {
	c.String(http.StatusOK, "pong")
}

type Handler struct {
	DB     *database.Queries
	Config *config.Config
}

func New(db *database.Queries, cfg *config.Config) *Handler {
	return &Handler{
		DB:     db,
		Config: cfg,
	}
}

func (h *Handler) GetLinks(c *gin.Context) {
	rangeParam := c.Query("range")

	if rangeParam != "" {
		offset, limit, err := parseRangeParams(rangeParam)
		if err != nil {
			c.JSON(http.StatusBadGateway, newRequestError(err.Error()))
			return
		}

		arg := database.GetLinksPageParams{
			Offset: offset,
			Limit:  limit,
		}

		links, err := h.DB.GetLinksPage(c.Request.Context(), arg)
		if err != nil {
			c.JSON(http.StatusBadGateway, newRequestError(err.Error()))
			return
		}
		c.JSON(http.StatusOK, links)
		return
	}

	links, err := h.DB.GetLinks(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusBadGateway, newRequestError(err.Error()))
		return
	}
	c.JSON(http.StatusOK, links)
}

func (h *Handler) GetLink(c *gin.Context) {
	linkID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadGateway, newRequestError("Invalid link ID"))
		return
	}

	link, err := h.DB.GetLink(c.Request.Context(), int64(linkID))

	if err != nil {
		c.JSON(http.StatusBadGateway, newRequestError(err.Error()))
		return
	}

	c.JSON(http.StatusOK, link)
}

type CreateLinkRequest struct {
	OriginalURL string `json:"original_url" binding:"required,url"`
	ShortName   string `json:"short_name"   binding:"omitempty,alphanum"`
}

func (h *Handler) CreateLink(c *gin.Context) {
	var req CreateLinkRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadGateway, newRequestError(err.Error()))
		return
	}

	if req.ShortName == "" {
		shortName, err := generateShortLinkName(c.Request.Context(), h.DB)
		if err != nil {
			c.JSON(http.StatusBadGateway, newRequestError(
				fmt.Sprintf("failed generate short name: %s", err.Error())),
			)
			return
		}

		req.ShortName = shortName
	}

	shortURL := fmt.Sprintf("%s/%s", h.Config.DomainURL, req.ShortName)

	params := database.CreateLinkParams{
		OriginalUrl: req.OriginalURL,
		ShortName:   req.ShortName,
		ShortUrl:    shortURL,
	}

	link, err := h.DB.CreateLink(c.Request.Context(), params)
	if err != nil {
		c.JSON(http.StatusBadGateway, newRequestError(err.Error()))
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"link": link,
	})
}

type UpdateLinkRequest struct {
	OriginalURL string `json:"original_url" binding:"required,url"`
	ShortName   string `json:"short_name"   binding:"omitempty,alphanum"`
}

func (h *Handler) UpdateLink(c *gin.Context) {
	linkID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadGateway, newRequestError("Invalid link ID"))
		return
	}

	var req UpdateLinkRequest

	if err = c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadGateway, newRequestError(err.Error()))
		return
	}

	if req.ShortName == "" {
		linkData, errGetLink := h.DB.GetLink(c.Request.Context(), int64(linkID))
		if errGetLink != nil {
			c.JSON(http.StatusBadGateway, newRequestError(errGetLink.Error()))
			return
		}

		req.ShortName = linkData.ShortName
	}

	params := database.UpdateLinkParams{
		ID:          int64(linkID),
		ShortName:   req.ShortName,
		OriginalUrl: req.OriginalURL,
		ShortUrl:    fmt.Sprintf("%s/%s", h.Config.DomainURL, req.ShortName),
	}

	updateLink, err := h.DB.UpdateLink(c.Request.Context(), params)
	if err != nil {
		c.JSON(http.StatusBadGateway, newRequestError(err.Error()))
		return
	}
	c.JSON(http.StatusOK, updateLink)
}

func (h *Handler) DeleteLink(c *gin.Context) {
	linkID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadGateway, newRequestError("Invalid link ID"))
		return
	}

	countDeletedLinks, err := h.DB.DeleteLink(c.Request.Context(), int64(linkID))
	if err != nil {
		c.JSON(http.StatusBadGateway, newRequestError("Invalid link ID"))
		return
	}

	if countDeletedLinks == 0 {
		c.JSON(http.StatusBadGateway, newRequestError(fmt.Sprintf("link with ID=%v not found", linkID)))
		return
	}

	c.Status(http.StatusNoContent)
}

func (h *Handler) DeleteAllLinks(c *gin.Context) {
	_, err := h.DB.DeleteAllLinks(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusBadGateway, newRequestError("Invalid link ID"))
		return
	}

	c.Status(http.StatusNoContent)
}

func newRequestError(msg string) gin.H {
	return gin.H{
		"error": msg,
	}
}

func parseRangeParams(params string) (int32, int32, error) {
	params = strings.Trim(params, "[]")
	parts := strings.Split(params, ",")

	countParts := 2

	if len(parts) != countParts {
		return 0, 0, errors.New("invalid range params")
	}

	offset, err := strconv.ParseInt(parts[0], 10, 32)
	if err != nil {
		return 0, 0, err
	}

	limit, err := strconv.ParseInt(parts[1], 10, 32)
	if err != nil {
		return 0, 0, err
	}

	return int32(offset), int32(limit), nil
}

func generateShortLinkName(ctx context.Context, db *database.Queries) (string, error) {
	digits := "0123456789"
	lower := "abcdefghijklmnopqrstuvwxyz"
	upper := "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	alpha := lower + upper
	alphaNumeric := digits + alpha

	alphaNumericBytes := []byte(alphaNumeric)
	rand.Shuffle(len(alphaNumericBytes), func(i, j int) {
		alphaNumericBytes[i], alphaNumericBytes[j] = alphaNumericBytes[j], alphaNumericBytes[i]
	})

	shortName := string(alphaNumericBytes[:6])

	links, err := db.GetLinksByName(ctx, shortName)
	if err != nil {
		return "", fmt.Errorf("failed connect to database: %w", err)
	}

	if len(links) != 0 {
		return generateShortLinkName(ctx, db)
	}

	return shortName, nil
}

package handlers

import (
	"fmt"
	"net/http"
	"strconv"

	"app/config"
	"app/database"
	"github.com/gin-gonic/gin"
)

func GetPing(c *gin.Context) {
	c.String(http.StatusOK, "pong")
}

func GetPanic(_ *gin.Context) {
	panic("test panic")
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
	links, err := h.DB.GetLinks(c.Request.Context())

	if err != nil {
		c.JSON(http.StatusBadGateway, NewRequestError(err.Error()))
	}
	c.JSON(http.StatusOK, links)
}

func (h *Handler) GetLink(c *gin.Context) {
	linkID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadGateway, NewRequestError("Invalid link ID"))
		return
	}

	link, err := h.DB.GetLink(c.Request.Context(), int64(linkID))

	if err != nil {
		c.JSON(http.StatusBadGateway, NewRequestError(err.Error()))
		return
	}

	c.JSON(http.StatusOK, link)
}

type CreateLinkRequest struct {
	OriginalURL string `json:"original_url" binding:"required,url"`
	ShortName   string `json:"short_name"   binding:"required,alphanum"`
}

func (h *Handler) CreateLink(c *gin.Context) {
	var req CreateLinkRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadGateway, NewRequestError(err.Error()))
	}

	shortURL := fmt.Sprintf("%s/%s", h.Config.DomainURL, req.ShortName)

	params := database.CreateLinkParams{
		OriginalUrl: req.OriginalURL,
		ShortName:   req.ShortName,
		ShortUrl:    shortURL,
	}

	link, err := h.DB.CreateLink(c.Request.Context(), params)
	if err != nil {
		c.JSON(http.StatusBadGateway, NewRequestError(err.Error()))
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"link": link,
	})
}

type UpdateLinkRequest struct {
	OriginalURL string `json:"original_url" binding:"required,url"`
	ShortName   string `json:"short_name"   binding:"required,alphanum"`
}

func (h *Handler) UpdateLink(c *gin.Context) {
	linkID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadGateway, NewRequestError("Invalid link ID"))
		return
	}

	var req UpdateLinkRequest

	if err = c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadGateway, NewRequestError(err.Error()))
		return
	}

	params := database.UpdateLinkParams{
		ID:          int64(linkID),
		ShortName:   req.ShortName,
		OriginalUrl: req.OriginalURL,
	}

	updateLink, err := h.DB.UpdateLink(c.Request.Context(), params)
	if err != nil {
		c.JSON(http.StatusBadGateway, NewRequestError(err.Error()))
		return
	}
	c.JSON(http.StatusOK, updateLink)
}

func (h *Handler) DeleteLink(c *gin.Context) {
	linkID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadGateway, NewRequestError("Invalid link ID"))
		return
	}

	_, err = h.DB.DeleteLink(c.Request.Context(), int64(linkID))
	if err != nil {
		c.JSON(http.StatusBadGateway, NewRequestError("Invalid link ID"))
		return
	}

	c.Status(http.StatusNoContent)
}

func NewRequestError(msg string) gin.H {
	return gin.H{
		"error": msg,
	}
}

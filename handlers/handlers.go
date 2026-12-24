package handlers

import (
	"net/http"

	"app/config"
	"app/database"
	"github.com/gin-gonic/gin"
)

var (
	reqInternalError  = newReqErr(http.StatusInternalServerError, "Internal server error")
	reqParseLinkIDErr = newReqErr(http.StatusBadRequest, "failed parse linkID, use only positive integer")
	reqLinkNotFound   = newReqErr(http.StatusNotFound, "link not found")
	reqInvalidBody    = newReqErr(http.StatusBadRequest, "invalid request body")
	reqConflictErr    = newReqErr(http.StatusConflict, "short name is already in use")
)

const (
	maxGenerateShortNameAttempts = 10
)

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

func GetPing(c *gin.Context) {
	c.String(http.StatusOK, "pong")
}

package handlers

import (
	"context"
	"log/slog"
	"net/http"

	"app/database"
	"github.com/gin-gonic/gin"
)

var (
	reqInternalError  = newReqErr(http.StatusInternalServerError, "Internal server error")
	reqParseLinkIDErr = newReqErr(http.StatusBadRequest, "failed parse linkID, use only positive integer")
	reqLinkNotFound   = newReqErr(http.StatusNotFound, "link not found")
	reqConflictErr    = newReqErr(http.StatusConflict, "short name is already in use")
)

const (
	maxGenerateShortNameAttempts = 10
)

type LinkRepository interface {
	GetLink(ctx context.Context, id int64) (database.Link, error)
	GetLinks(ctx context.Context) ([]database.Link, error)
	GetLinksByName(ctx context.Context, shortName string) (database.Link, error)
	GetLinksPage(ctx context.Context, arg database.GetLinksPageParams) ([]database.Link, error)

	CreateLink(ctx context.Context, arg database.CreateLinkParams) (database.Link, error)
	UpdateLink(ctx context.Context, arg database.UpdateLinkParams) (database.Link, error)
	DeleteLink(ctx context.Context, id int64) (int64, error)
}

type Handler struct {
	DB        LinkRepository
	DomainURL string
	Logger    *slog.Logger
}

func New(db LinkRepository, domainURL string, logger *slog.Logger) *Handler {
	return &Handler{
		DB:        db,
		DomainURL: domainURL,
		Logger:    logger,
	}
}

func GetPing(c *gin.Context) {
	c.String(http.StatusOK, "pong")
}

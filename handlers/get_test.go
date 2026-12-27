package handlers_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"app/handlers"
	"app/logger"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPingRoute(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.GET("/ping", handlers.GetPing)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodGet, "/ping", nil)
	router.ServeHTTP(w, req)

	assert.Equal(t, 200, w.Code)
	assert.Equal(t, "pong", w.Body.String())
}

func TestGetLinks(t *testing.T) {
	gin.SetMode(gin.TestMode)

	fakeDB := NewFakeDatabase()
	fakeDB.SetupStorage()

	emptytFakeDB := NewFakeDatabase()

	log := logger.Setup()
	h := handlers.New(emptytFakeDB, DomainURL, log)
	router := gin.New()
	router.GET("/api/links", h.GetLinks)

	t.Run("Get with empty database", func(t *testing.T) {
		req := httptest.NewRequest(
			http.MethodGet,
			"/api/links",
			nil,
		)

		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusOK, w.Result().StatusCode)
		require.Equal(t, "[]", w.Body.String())
	})

	h.DB = fakeDB

	t.Run("Get with filled database", func(t *testing.T) {
		req := httptest.NewRequest(
			http.MethodGet,
			"/api/links",
			nil,
		)

		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusOK, w.Result().StatusCode)

		links, _ := fakeDB.GetLinks(t.Context())
		linksJSON, _ := fakeDB.JSON(links)

		require.JSONEq(t, linksJSON, w.Body.String())
	})
}

func TestGetLinksWithPaginations(t *testing.T) {
	gin.SetMode(gin.TestMode)

	fakeDB := NewFakeDatabase()
	fakeDB.SetupStorage()

	emptyFakeDB := NewFakeDatabase()

	allLinks, err := fakeDB.GetLinks(t.Context())
	require.NoError(t, err)

	allLinksJSON, err := fakeDB.JSON(allLinks)
	require.NoError(t, err)

	linksPart1JSON, err := fakeDB.JSON(allLinks[5:6])
	require.NoError(t, err)

	linksPart2JSON, err := fakeDB.JSON(allLinks[2:6])
	require.NoError(t, err)

	td := []struct {
		name       string
		db         *FakeDatabase
		offset     any
		limit      any
		wantStatus int
		wantBody   string
	}{
		{
			name:       "request with invalid range offset",
			db:         emptyFakeDB,
			offset:     "invalidOffset",
			limit:      "10",
			wantStatus: http.StatusBadRequest,
			wantBody:   `{"error": "failed parse offset, use only non-negative integer value for offset"}`,
		},
		{
			name:       "request with invalid range offset with duble value",
			db:         emptyFakeDB,
			offset:     "invalidOffset, asdaw,",
			limit:      "10",
			wantStatus: http.StatusBadRequest,
			wantBody:   `{"error": "invalid count params, use only 2 non-negative integer value like as .../api/links?range=[2,4]"}`,
		},
		{
			name:       "request with negative range offset",
			db:         emptyFakeDB,
			offset:     "-1",
			limit:      "10",
			wantStatus: http.StatusBadRequest,
			wantBody:   `{"error": "invalid validate params, use only non-negative integer value"}`,
		},
		{
			name:       "request with invalid range limit",
			db:         emptyFakeDB,
			offset:     "0",
			limit:      "invalidLimit",
			wantStatus: http.StatusBadRequest,
			wantBody:   `{"error": "failed parse limit, use only non-negative integer value for limit"}`,
		},
		{
			name:       "request with negative range limit",
			db:         emptyFakeDB,
			offset:     "1",
			limit:      "-10",
			wantStatus: http.StatusBadRequest,
			wantBody:   `{"error": "invalid validate params, use only non-negative integer value"}`,
		},
		{
			name:       "request with range offset biggest than count database rows",
			db:         emptyFakeDB,
			offset:     "10",
			limit:      "20",
			wantStatus: http.StatusOK,
			wantBody:   `[]`,
		},
		{
			name:       "request with range limit biggest than count database rows (with 0 count rows in database)",
			db:         emptyFakeDB,
			offset:     "0",
			limit:      "10",
			wantStatus: http.StatusOK,
			wantBody:   `[]`,
		},
		{
			name:       "request with range limit biggest than count database rows",
			db:         fakeDB,
			offset:     "0",
			limit:      "20",
			wantStatus: http.StatusOK,
			wantBody:   allLinksJSON,
		},
		{
			name:       "request with range offset biggest than limit",
			db:         fakeDB,
			offset:     "5",
			limit:      "1",
			wantStatus: http.StatusOK,
			wantBody:   linksPart1JSON,
		},
		{
			name:       "request with zero range params",
			db:         fakeDB,
			offset:     "0",
			limit:      "0",
			wantStatus: http.StatusOK,
			wantBody:   `[]`,
		},
		{
			name:       "request with valid range params",
			db:         fakeDB,
			offset:     "2",
			limit:      "4",
			wantStatus: http.StatusOK,
			wantBody:   linksPart2JSON,
		},
	}

	for _, data := range td {
		t.Run(data.name, func(t *testing.T) {
			log := logger.Setup()
			h := handlers.New(data.db, DomainURL, log)

			router := gin.New()
			router.GET("/api/links", h.GetLinks)

			params := url.Values{}
			params.Set("range", fmt.Sprintf("[%s, %s]", data.offset, data.limit))

			req := httptest.NewRequest(
				http.MethodGet,
				"/api/links?"+params.Encode(),
				nil,
			)

			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			require.Equal(t, data.wantStatus, w.Result().StatusCode)
			require.JSONEq(t, data.wantBody, w.Body.String())
		})
	}
}

func TestGetLink(t *testing.T) {
	gin.SetMode(gin.TestMode)

	fakeDB := NewFakeDatabase()
	fakeDB.SetupStorage()

	log := logger.Setup()
	h := handlers.New(fakeDB, DomainURL, log)

	router := gin.New()
	router.GET("/api/links/:id", h.GetLink)

	linkJSON, err := fakeDB.JSON(fakeDB.storage[2])
	require.NoError(t, err)

	td := []struct {
		name       string
		ID         any
		wantStatus int
		wantBody   string
	}{
		{
			name:       "request with invalid link ID",
			ID:         "letters",
			wantStatus: http.StatusBadRequest,
			wantBody:   `{"error": "failed parse linkID, use only positive integer"}`,
		},
		{
			name:       "request with zero ID",
			ID:         0,
			wantStatus: http.StatusBadRequest,
			wantBody:   `{"error": "failed parse linkID, use only positive integer"}`,
		},
		{
			name:       "request with non-existent ID",
			ID:         500,
			wantStatus: http.StatusNotFound,
			wantBody:   `{"error": "link not found"}`,
		},
		{
			name:       "request with valid ID",
			ID:         2,
			wantStatus: http.StatusOK,
			wantBody:   linkJSON,
		},
	}

	for _, data := range td {
		t.Run(data.name, func(t *testing.T) {
			req := httptest.NewRequest(
				http.MethodGet,
				fmt.Sprintf("/api/links/%v", data.ID),
				nil,
			)

			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			require.Equal(t, data.wantStatus, w.Result().StatusCode)
			require.JSONEq(t, data.wantBody, w.Body.String())
		})
	}
}

func TestRedirect(t *testing.T) {
	gin.SetMode(gin.TestMode)

	fakeDB := NewFakeDatabase()
	fakeDB.SetupStorage()

	logger := logger.Setup()
	h := handlers.New(fakeDB, DomainURL, logger)

	router := gin.New()
	router.GET("/:shortName", h.Redirect)

	link := fakeDB.storage[2]

	td := []struct {
		name          string
		linkShortName string
		wantStatus    int
		wantBody      string
	}{
		{
			name: "request with invalid shortName (integer)", linkShortName: "notFoundLinkName",
			wantStatus: http.StatusNotFound, wantBody: `{"error":"link not found"}`,
		},
		{
			name: "request with valid shortName", linkShortName: link.ShortName,
			wantStatus: http.StatusFound, wantBody: fmt.Sprintf(`<a href="%s">Found</a>.`+"\n\n", link.OriginalUrl),
		},
	}

	for _, data := range td {
		t.Run(data.name, func(t *testing.T) {
			req := httptest.NewRequest(
				http.MethodGet,
				fmt.Sprintf("/%s", data.linkShortName),
				nil,
			)

			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			require.Equal(t, data.wantStatus, w.Result().StatusCode)
			require.Equal(t, data.wantBody, w.Body.String())
		})
	}
}

package handlers_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"app/handlers"
	"app/logger"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestCreateLink(t *testing.T) {
	gin.SetMode(gin.TestMode)

	td := []struct {
		name        string
		originalURL string
		shortName   string
		wantStatus  int
		wantBody    string
	}{
		{
			name:        "request with empty original_url",
			originalURL: "",
			shortName:   "test",
			wantStatus:  http.StatusBadRequest,
			wantBody:    `{"error": "original_url is required"}`,
		},
		{
			name:        "request with invalid original_url",
			originalURL: "http//google.com",
			shortName:   "google",
			wantStatus:  http.StatusBadRequest,
			wantBody:    `{"error": "original_url must be a URL"}`,
		},
		{
			name:        "request with already used short_url",
			originalURL: "https://ya.ru",
			shortName:   "ya",
			wantStatus:  http.StatusConflict,
			wantBody:    `{"error": "short name is already in use"}`,
		},
		{
			name:        "request with valid params",
			originalURL: "https://go.dev/",
			shortName:   "GO",
			wantStatus:  http.StatusCreated,
			wantBody:    "",
		},
		{
			name:        "request with auto generation short_name",
			originalURL: "https://go.dev/",
			shortName:   "",
			wantStatus:  http.StatusCreated,
			wantBody:    "",
		},
	}

	for _, data := range td {
		t.Run(data.name, func(t *testing.T) {
			fakeDB := NewFakeDatabase()
			fakeDB.SetupStorage()

			log := logger.Setup()
			h := handlers.New(fakeDB, DomainURL, log)
			router := gin.New()
			router.POST("/api/links", h.CreateLink)

			body, err := json.Marshal(map[string]string{
				"original_url": data.originalURL,
				"short_name":   data.shortName,
			})
			require.NoError(t, err)

			req := httptest.NewRequest(
				http.MethodPost,
				"/api/links",
				bytes.NewReader(body),
			)

			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			require.Equal(t, data.wantStatus, w.Result().StatusCode)
			if data.wantStatus == http.StatusCreated && w.Result().StatusCode == http.StatusCreated {
				createdLink := fakeDB.storage[fakeDB.lastID-1]
				createdLinkJSON, errToJSONCreatedLink := fakeDB.JSON(createdLink)
				require.NoError(t, errToJSONCreatedLink)

				require.JSONEq(t, createdLinkJSON, w.Body.String())
				return
			}

			require.JSONEq(t, data.wantBody, w.Body.String())
		})
	}
}

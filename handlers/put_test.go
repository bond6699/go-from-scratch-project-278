package handlers_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"app/database"
	"app/handlers"
	"app/logger"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestUpdate(t *testing.T) {
	gin.SetMode(gin.TestMode)

	fakeDB := NewFakeDatabase()
	fakeDB.SetupStorage()

	log := logger.Setup()
	h := handlers.New(fakeDB, DomainURL, log)
	router := gin.New()
	router.PUT("/api/links/:id", h.UpdateLink)

	link1 := fakeDB.storage[1]
	link2 := fakeDB.storage[2]

	link1JSON, err := fakeDB.JSON(link1)
	require.NoError(t, err)

	updatedLink := database.Link{
		ID:          link1.ID,
		CreatedAt:   link1.CreatedAt,
		OriginalUrl: "http://go.dev/",
		ShortName:   "GO",
		ShortUrl:    h.DomainURL + "/GO",
	}
	updatedLinkJSON, err := fakeDB.JSON(updatedLink)
	require.NoError(t, err)

	td := []struct {
		name        string
		linkID      any
		originalURL string
		shortName   string
		wantStatus  int
		wantBody    string
	}{
		{
			name:        "request with invalid ID",
			linkID:      "invalidID",
			originalURL: "",
			shortName:   link1.ShortName,
			wantStatus:  http.StatusBadRequest,
			wantBody:    `{"error": "failed parse linkID, use only positive integer"}`,
		},
		{
			name:        "request with non-existent ID",
			linkID:      500,
			originalURL: "",
			shortName:   link1.ShortName,
			wantStatus:  http.StatusNotFound,
			wantBody:    `{"error": "link not found"}`,
		},
		{
			name:        "request with zero ID",
			linkID:      0,
			originalURL: "",
			shortName:   link1.ShortName,
			wantStatus:  http.StatusBadRequest,
			wantBody:    `{"error": "failed parse linkID, use only positive integer"}`,
		},
		{
			name:        "request with empty original_url",
			linkID:      int(link1.ID),
			originalURL: "",
			shortName:   link1.ShortName,
			wantStatus:  http.StatusBadRequest,
			wantBody:    `{"error": "original_url is required"}`,
		},
		{
			name:        "request with invalid original_url",
			linkID:      int(link1.ID),
			originalURL: "invalidOriginaURL",
			shortName:   link1.ShortName,
			wantStatus:  http.StatusBadRequest,
			wantBody:    `{"error": "original_url must be a URL"}`,
		},
		{
			name:        "request with already used short_name",
			linkID:      int(link1.ID),
			originalURL: link1.OriginalUrl,
			shortName:   link2.ShortName,
			wantStatus:  http.StatusConflict,
			wantBody:    `{"error": "short name is already in use"}`,
		},
		{
			name:        "request with empty short_name (must be without changes)",
			linkID:      int(link1.ID),
			originalURL: link1.OriginalUrl,
			shortName:   "",
			wantStatus:  http.StatusOK,
			wantBody:    link1JSON,
		},
		{
			name:        "request with old link attrs (must be without changes)",
			linkID:      int(link1.ID),
			originalURL: link1.OriginalUrl,
			shortName:   link1.ShortName,
			wantStatus:  http.StatusOK,
			wantBody:    link1JSON,
		},
		{
			name:        "request with new valid link attrs",
			linkID:      int(link1.ID),
			originalURL: updatedLink.OriginalUrl,
			shortName:   updatedLink.ShortName,
			wantStatus:  http.StatusOK,
			wantBody:    updatedLinkJSON,
		},
	}

	for _, data := range td {
		t.Run(data.name, func(t *testing.T) {
			linkID, ok := data.linkID.(int)

			var linkBeforeUpdateRequest database.Link
			var linkAfterUpdateRequest database.Link

			if ok {
				linkBeforeUpdateRequest = fakeDB.storage[int64(linkID)]
			}

			body, errMarshalingBody := json.Marshal(map[string]string{
				"original_url": data.originalURL,
				"short_name":   data.shortName,
			})
			require.NoError(t, errMarshalingBody)

			req := httptest.NewRequest(
				http.MethodPut,
				fmt.Sprintf("/api/links/%v", data.linkID),
				bytes.NewReader(body),
			)

			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			require.Equal(t, data.wantStatus, w.Result().StatusCode)
			require.JSONEq(t, data.wantBody, w.Body.String())

			if data.wantStatus != http.StatusOK && w.Result().StatusCode != http.StatusOK {
				if ok {
					linkAfterUpdateRequest = fakeDB.storage[int64(linkID)]
				}

				require.Equal(t, linkBeforeUpdateRequest, linkAfterUpdateRequest)
			} else {
				require.NotEqual(t, linkBeforeUpdateRequest, linkAfterUpdateRequest)
			}
		})
	}
}

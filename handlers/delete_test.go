package handlers_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"app/handlers"
	"app/logger"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestDelete(t *testing.T) {
	gin.SetMode(gin.TestMode)

	fakeDB := NewFakeDatabase()
	fakeDB.SetupStorage()

	log := logger.Setup()
	h := handlers.New(fakeDB, DomainURL, log)
	router := gin.New()
	router.DELETE("/api/links/:id", h.DeleteLink)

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
			wantStatus: http.StatusNoContent,
			wantBody:   "",
		},
	}

	for _, data := range td {
		t.Run(data.name, func(t *testing.T) {
			req := httptest.NewRequest(
				http.MethodDelete,
				fmt.Sprintf("/api/links/%v", data.ID),
				nil,
			)

			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			require.Equal(t, data.wantStatus, w.Result().StatusCode)
			if data.wantStatus == http.StatusNoContent && w.Result().StatusCode == http.StatusNoContent {
				require.Empty(t, w.Body.String())
				return
			}

			require.JSONEq(t, data.wantBody, w.Body.String())
		})
	}
}

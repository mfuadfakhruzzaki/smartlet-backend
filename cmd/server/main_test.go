package main

import (
	"github.com/gin-gonic/gin"
	"net/http/httptest"
	"swiflet-backend/internal/config"
	"testing"
)

func TestRoutes(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := setupRouter(&config.Config{}, nil, nil, nil, nil, nil, nil, nil, nil)
	for _, test := range []struct {
		method, path string
		status       int
	}{{"GET", "/health", 200}, {"HEAD", "/health", 200}, {"GET", "/v1/ebooks/1/download", 401}, {"POST", "/v1/upload/ebook", 401}} {
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(test.method, test.path, nil))
		if w.Code != test.status {
			t.Errorf("%s %s: %d", test.method, test.path, w.Code)
		}
	}
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	notImplemented(c)
	if w.Code != 501 {
		t.Fatal(w.Code)
	}
}

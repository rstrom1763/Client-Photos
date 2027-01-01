package main

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestStaticHandlerSetsCacheControlHeader(t *testing.T) {
	gin.SetMode(gin.TestMode)

	payload, err := gzipBytes([]byte("body{}"))
	if err != nil {
		t.Fatalf("gzipBytes failed: %v", err)
	}

	router := gin.New()
	router.Use(StaticHandler(map[string][]byte{"home.css": payload}))

	req := httptest.NewRequest(http.MethodGet, "/static/css/home.css", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if got := rec.Header().Get("Cache-Control"); got != "max-age=1800" {
		t.Errorf("Cache-Control = %q, want %q", got, "max-age=1800")
	}
	if got := rec.Header().Get("Content-Encoding"); got != "gzip" {
		t.Errorf("Content-Encoding = %q, want %q", got, "gzip")
	}
}

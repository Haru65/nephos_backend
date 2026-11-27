package api

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestUnknownResourceReturnsNotFound(t *testing.T) {
	gin.SetMode(gin.TestMode)
	handler := NewHandler(nil)
	recorder := httptest.NewRecorder()
	context, _ := gin.CreateTestContext(recorder)
	context.Request = httptest.NewRequest(http.MethodGet, "/unknown", nil)
	context.Params = gin.Params{{Key: "resource", Value: "unknown"}}

	handler.List(context)
	if recorder.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", recorder.Code)
	}
}

func TestRegisteredRoutesDoNotConflict(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	handler := NewHandler(nil)
	handler.RegisterRoutes(router.Group("/api/v1"))
	if len(router.Routes()) != len(handler.resources)*5 {
		t.Fatalf("expected %d routes, got %d", len(handler.resources)*5, len(router.Routes()))
	}
}

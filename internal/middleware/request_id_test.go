package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func newRequestIDRouter(captured *string) *gin.Engine {
	gin.SetMode(gin.TestMode)

	r := gin.New()
	r.Use(RequestID())
	r.GET("/", func(c *gin.Context) {
		*captured = GetRequestID(c)
		c.Status(http.StatusNoContent)
	})

	return r
}

func TestRequestIDGeneratedWhenMissing(t *testing.T) {
	var captured string
	r := newRequestIDRouter(&captured)

	recorder := httptest.NewRecorder()
	r.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/", nil))

	if captured == "" {
		t.Fatal("expected a generated request id in context")
	}

	if got := recorder.Header().Get(RequestIDHeader); got != captured {
		t.Fatalf("expected response header %q to match context id %q", got, captured)
	}
}

func TestRequestIDKeepsIncomingValue(t *testing.T) {
	var captured string
	r := newRequestIDRouter(&captured)

	request := httptest.NewRequest(http.MethodGet, "/", nil)
	request.Header.Set(RequestIDHeader, "trace-from-gateway")

	recorder := httptest.NewRecorder()
	r.ServeHTTP(recorder, request)

	if captured != "trace-from-gateway" {
		t.Fatalf("expected incoming request id to be preserved, got %q", captured)
	}
}

func TestRequestIDIsUniquePerRequest(t *testing.T) {
	var first, second string
	r := newRequestIDRouter(&first)

	r.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/", nil))

	r2 := newRequestIDRouter(&second)
	r2.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/", nil))

	if first == second {
		t.Fatal("expected different request ids for separate requests")
	}
}

package middleware

import (
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/yaotw718/knowledgeos_backend/internal/auth"
)

type stubTokenManager struct {
	userID uint64
	err    error
}

func (s stubTokenManager) Issue(uint64) (string, time.Time, error) {
	return "", time.Time{}, nil
}

func (s stubTokenManager) Parse(string) (uint64, error) {
	return s.userID, s.err
}

func TestRequireAuth(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tests := []struct {
		name       string
		header     string
		parseErr   error
		wantStatus int
		wantCode   int
	}{
		{
			name:       "missing header",
			wantStatus: http.StatusUnauthorized,
			wantCode:   40100,
		},
		{
			name:       "wrong scheme",
			header:     "Token abc",
			wantStatus: http.StatusUnauthorized,
			wantCode:   40100,
		},
		{
			name:       "empty credentials",
			header:     "Bearer ",
			wantStatus: http.StatusUnauthorized,
			wantCode:   40100,
		},
		{
			name:       "invalid token",
			header:     "Bearer broken",
			parseErr:   auth.ErrInvalidToken,
			wantStatus: http.StatusUnauthorized,
			wantCode:   40100,
		},
		{
			name:       "expired token",
			header:     "Bearer expired",
			parseErr:   auth.ErrExpiredToken,
			wantStatus: http.StatusUnauthorized,
			wantCode:   40101,
		},
		{
			name:       "valid token",
			header:     "Bearer valid",
			wantStatus: http.StatusOK,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var gotUserID uint64
			handlerCalled := false

			r := gin.New()
			r.Use(RequireAuth(stubTokenManager{userID: 7, err: tt.parseErr}))
			r.GET("/me", func(c *gin.Context) {
				handlerCalled = true
				gotUserID, _ = UserID(c)
				c.Status(http.StatusOK)
			})

			request := httptest.NewRequest(http.MethodGet, "/me", nil)
			if tt.header != "" {
				request.Header.Set("Authorization", tt.header)
			}

			recorder := httptest.NewRecorder()
			r.ServeHTTP(recorder, request)

			if recorder.Code != tt.wantStatus {
				t.Fatalf("expected status %d, got %d", tt.wantStatus, recorder.Code)
			}

			if tt.wantCode == 0 {
				if !handlerCalled {
					t.Fatal("expected handler to run for a valid token")
				}

				if gotUserID != 7 {
					t.Fatalf("expected user id 7 in context, got %d", gotUserID)
				}

				return
			}

			if handlerCalled {
				t.Fatal("expected handler to be aborted")
			}

			if !strings.Contains(recorder.Body.String(), `"code":`+strconv.Itoa(tt.wantCode)) {
				t.Fatalf("expected body to contain code %d, got %s", tt.wantCode, recorder.Body.String())
			}
		})
	}
}

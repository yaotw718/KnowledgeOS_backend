package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/yaotw718/knowledgeos_backend/internal/model"
	"github.com/yaotw718/knowledgeos_backend/internal/service"
)

type stubAuthService struct {
	result service.AuthResult
	err    error
}

func (s *stubAuthService) Register(context.Context, string, string, string) (service.AuthResult, error) {
	return s.result, s.err
}

func (s *stubAuthService) Login(context.Context, string, string) (service.AuthResult, error) {
	return s.result, s.err
}

func (s *stubAuthService) GetUser(context.Context, uint64) (*model.User, error) {
	return s.result.User, s.err
}

func newAuthResult() service.AuthResult {
	return service.AuthResult{
		User: &model.User{
			ID:           1,
			Email:        "user@example.com",
			PasswordHash: "$2a$12$should-never-leak",
			Nickname:     "User",
			CreatedAt:    time.Now(),
		},
		Token:     "signed-token",
		ExpiresAt: time.Now().Add(time.Hour),
	}
}

func performAuthRequest(t *testing.T, handler gin.HandlerFunc, body string) *httptest.ResponseRecorder {
	t.Helper()

	recorder := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(recorder)
	ctx.Request = httptest.NewRequest(http.MethodPost, "/", bytes.NewBufferString(body))
	ctx.Request.Header.Set("Content-Type", "application/json")

	handler(ctx)

	return recorder
}

func TestRegisterHandler(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tests := []struct {
		name       string
		body       string
		err        error
		wantStatus int
		wantCode   int
	}{
		{
			name:       "empty body",
			body:       "",
			wantStatus: http.StatusBadRequest,
			wantCode:   40000,
		},
		{
			name:       "password too short",
			body:       `{"email":"user@example.com","password":"short","nickname":"User"}`,
			wantStatus: http.StatusBadRequest,
			wantCode:   40000,
		},
		{
			name:       "invalid email",
			body:       `{"email":"not-an-email","password":"password123","nickname":"User"}`,
			wantStatus: http.StatusBadRequest,
			wantCode:   40000,
		},
		{
			name:       "email taken",
			body:       `{"email":"user@example.com","password":"password123","nickname":"User"}`,
			err:        service.ErrEmailTaken,
			wantStatus: http.StatusConflict,
			wantCode:   40900,
		},
		{
			name:       "password with leading space",
			body:       `{"email":"user@example.com","password":" password123","nickname":"User"}`,
			err:        service.ErrPasswordPadding,
			wantStatus: http.StatusBadRequest,
			wantCode:   40010,
		},
		{
			name:       "created",
			body:       `{"email":"user@example.com","password":"password123","nickname":"User"}`,
			wantStatus: http.StatusCreated,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := NewAuthHandler(&stubAuthService{result: newAuthResult(), err: tt.err})
			recorder := performAuthRequest(t, h.Register, tt.body)

			if recorder.Code != tt.wantStatus {
				t.Fatalf("expected status %d, got %d: %s", tt.wantStatus, recorder.Code, recorder.Body.String())
			}

			if tt.wantCode != 0 {
				if !strings.Contains(recorder.Body.String(), `"code":`+strconv.Itoa(tt.wantCode)) {
					t.Fatalf("expected code %d, got %s", tt.wantCode, recorder.Body.String())
				}

				return
			}

			if strings.Contains(recorder.Body.String(), "password") {
				t.Fatalf("response must not contain password fields: %s", recorder.Body.String())
			}

			var body struct {
				Data struct {
					Token string `json:"token"`
					User  struct {
						Email string `json:"email"`
					} `json:"user"`
				} `json:"data"`
			}

			if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil {
				t.Fatalf("decode body: %v", err)
			}

			if body.Data.Token != "signed-token" || body.Data.User.Email != "user@example.com" {
				t.Fatalf("unexpected response: %+v", body.Data)
			}
		})
	}
}

func TestLoginHandler(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tests := []struct {
		name       string
		body       string
		err        error
		wantStatus int
		wantCode   int
	}{
		{
			name:       "invalid credentials",
			body:       `{"email":"user@example.com","password":"wrong-password"}`,
			err:        service.ErrInvalidCredentials,
			wantStatus: http.StatusUnauthorized,
			wantCode:   40102,
		},
		{
			name:       "password with trailing space",
			body:       `{"email":"user@example.com","password":"password123 "}`,
			err:        service.ErrPasswordPadding,
			wantStatus: http.StatusBadRequest,
			wantCode:   40010,
		},
		{
			// 25 个中文字符是 75 字节，validator 按字符数会放过，service 必须拦下。
			name:       "password exceeds bcrypt 72 bytes",
			body:       `{"email":"user@example.com","password":"` + strings.Repeat("密", 25) + `"}`,
			err:        service.ErrPasswordTooLong,
			wantStatus: http.StatusBadRequest,
			wantCode:   40011,
		},
		{
			name:       "missing password",
			body:       `{"email":"user@example.com"}`,
			wantStatus: http.StatusBadRequest,
			wantCode:   40000,
		},
		{
			name:       "success",
			body:       `{"email":"user@example.com","password":"password123"}`,
			wantStatus: http.StatusOK,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := NewAuthHandler(&stubAuthService{result: newAuthResult(), err: tt.err})
			recorder := performAuthRequest(t, h.Login, tt.body)

			if recorder.Code != tt.wantStatus {
				t.Fatalf("expected status %d, got %d: %s", tt.wantStatus, recorder.Code, recorder.Body.String())
			}

			if tt.wantCode != 0 && !strings.Contains(recorder.Body.String(), `"code":`+strconv.Itoa(tt.wantCode)) {
				t.Fatalf("expected code %d, got %s", tt.wantCode, recorder.Body.String())
			}
		})
	}
}

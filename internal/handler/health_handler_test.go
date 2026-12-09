package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/yaotw718/knowledgeos_backend/internal/service"
)

type stubHealthService struct {
	report service.HealthReport
}

func (s *stubHealthService) Check(_ context.Context) service.HealthReport {
	return s.report
}

func TestHealthHandlerCheck(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tests := []struct {
		name         string
		report       service.HealthReport
		wantHTTP     int
		wantCode     int
		wantBodyStat string
	}{
		{
			name: "healthy returns 200",
			report: service.HealthReport{
				Service:  "knowledgeos-backend",
				Version:  "0.1.0",
				Status:   service.HealthStatusOK,
				Database: service.ComponentStatusOK,
			},
			wantHTTP:     http.StatusOK,
			wantCode:     0,
			wantBodyStat: "ok",
		},
		{
			name: "degraded returns 503 so probes can see it",
			report: service.HealthReport{
				Service:  "knowledgeos-backend",
				Version:  "0.1.0",
				Status:   service.HealthStatusDegraded,
				Database: service.ComponentStatusUnavailable,
			},
			wantHTTP:     http.StatusServiceUnavailable,
			wantCode:     50300,
			wantBodyStat: "degraded",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			recorder := httptest.NewRecorder()
			ctx, _ := gin.CreateTestContext(recorder)
			ctx.Request = httptest.NewRequest(http.MethodGet, "/api/v1/health", nil)

			h := NewHealthHandler(&stubHealthService{report: tt.report})
			h.Check(ctx)

			if recorder.Code != tt.wantHTTP {
				t.Fatalf("expected http status %d, got %d", tt.wantHTTP, recorder.Code)
			}

			var body struct {
				Code int `json:"code"`
				Data struct {
					Status   string `json:"status"`
					Database string `json:"database"`
				} `json:"data"`
			}

			if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil {
				t.Fatalf("failed to decode response body: %v", err)
			}

			if body.Code != tt.wantCode {
				t.Fatalf("expected business code %d, got %d", tt.wantCode, body.Code)
			}

			if body.Data.Status != tt.wantBodyStat {
				t.Fatalf("expected body status %q, got %q", tt.wantBodyStat, body.Data.Status)
			}
		})
	}
}

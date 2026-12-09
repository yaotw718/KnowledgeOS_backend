package service

import (
	"context"
	"errors"
	"testing"
	"time"
)

type stubHealthRepository struct {
	pingErr    error
	pingCalled bool
	hasTimeout bool
}

func (s *stubHealthRepository) Ping(ctx context.Context) error {
	s.pingCalled = true
	_, s.hasTimeout = ctx.Deadline()
	return s.pingErr
}

func TestHealthCheck(t *testing.T) {
	tests := []struct {
		name         string
		pingErr      error
		wantStatus   HealthStatus
		wantDatabase ComponentStatus
	}{
		{
			name:         "database reachable",
			wantStatus:   HealthStatusOK,
			wantDatabase: ComponentStatusOK,
		},
		{
			name:         "database unreachable",
			pingErr:      errors.New("connection refused"),
			wantStatus:   HealthStatusDegraded,
			wantDatabase: ComponentStatusUnavailable,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &stubHealthRepository{pingErr: tt.pingErr}
			svc := NewHealthService(repo, "knowledgeos-backend", "test-version")

			report := svc.Check(context.Background())

			if !repo.pingCalled {
				t.Fatal("expected repository Ping to be called")
			}

			if !repo.hasTimeout {
				t.Fatal("expected Ping context to carry a deadline")
			}

			if report.Status != tt.wantStatus {
				t.Fatalf("expected status %q, got %q", tt.wantStatus, report.Status)
			}

			if report.Database != tt.wantDatabase {
				t.Fatalf("expected database %q, got %q", tt.wantDatabase, report.Database)
			}

			if report.Service != "knowledgeos-backend" || report.Version != "test-version" {
				t.Fatalf("unexpected service metadata: %+v", report)
			}
		})
	}
}

func TestHealthCheckHonoursCallerDeadline(t *testing.T) {
	repo := &stubHealthRepository{}
	svc := NewHealthService(repo, "knowledgeos-backend", "test-version")

	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()

	svc.Check(ctx)

	if !repo.hasTimeout {
		t.Fatal("expected caller deadline to be propagated to the repository")
	}
}

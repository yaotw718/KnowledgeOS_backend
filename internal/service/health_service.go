package service

import (
	"context"
	"time"

	"github.com/yaotw718/knowledgeos_backend/internal/repository"
)

// healthPingTimeout 限制探活耗时，避免健康检查本身把请求拖死。
const healthPingTimeout = 2 * time.Second

type HealthStatus string

const (
	HealthStatusOK       HealthStatus = "ok"
	HealthStatusDegraded HealthStatus = "degraded"
)

type ComponentStatus string

const (
	ComponentStatusOK          ComponentStatus = "ok"
	ComponentStatusUnavailable ComponentStatus = "unavailable"
)

// HealthReport 是业务层对“系统当前状态”的描述，不含任何 HTTP 概念。
type HealthReport struct {
	Service  string
	Version  string
	Status   HealthStatus
	Database ComponentStatus
}

type HealthService interface {
	Check(ctx context.Context) HealthReport
}

type healthService struct {
	repo        repository.HealthRepository
	serviceName string
	version     string
}

func NewHealthService(repo repository.HealthRepository, serviceName string, version string) HealthService {
	return &healthService{
		repo:        repo,
		serviceName: serviceName,
		version:     version,
	}
}

// Check 只判断“是否降级”，不决定返回 200 还是 503。
// 把传输层语义留给 handler，是这层存在的意义。
func (s *healthService) Check(ctx context.Context) HealthReport {
	report := HealthReport{
		Service:  s.serviceName,
		Version:  s.version,
		Status:   HealthStatusOK,
		Database: ComponentStatusOK,
	}

	pingCtx, cancel := context.WithTimeout(ctx, healthPingTimeout)
	defer cancel()

	if err := s.repo.Ping(pingCtx); err != nil {
		report.Status = HealthStatusDegraded
		report.Database = ComponentStatusUnavailable
	}

	return report
}

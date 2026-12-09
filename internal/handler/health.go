package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/yaotw718/knowledgeos_backend/internal/dto"
	"github.com/yaotw718/knowledgeos_backend/internal/response"
	"github.com/yaotw718/knowledgeos_backend/internal/service"
)

// HealthHandler 只做协议转换：把 HTTP 请求交给 service，再把结果转成响应。
// 它不持有 *gorm.DB，也不写业务判断。
type HealthHandler struct {
	health service.HealthService
}

func NewHealthHandler(health service.HealthService) *HealthHandler {
	return &HealthHandler{health: health}
}

func (h *HealthHandler) Check(c *gin.Context) {
	report := h.health.Check(c.Request.Context())

	payload := dto.HealthResponse{
		Service:  report.Service,
		Version:  report.Version,
		Status:   string(report.Status),
		Database: string(report.Database),
	}

	// 降级必须让探针看见：返回 200 会让 K8s / 负载均衡误判为健康，
	// 于是故障实例被继续打流量，这比直接失败更难排查。
	if report.Status != service.HealthStatusOK {
		response.JSON(c, http.StatusServiceUnavailable, response.CodeDegraded, "service degraded", payload)
		return
	}

	response.Success(c, payload)
}

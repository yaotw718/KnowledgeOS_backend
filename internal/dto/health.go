package dto

// HealthResponse 是 GET /api/v1/health 的响应体。
// 它是对外契约，与 model 解耦：数据库字段变动不会直接泄漏到 API。
type HealthResponse struct {
	Service  string `json:"service"`
	Version  string `json:"version"`
	Status   string `json:"status"`
	Database string `json:"database"`
}

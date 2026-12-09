package repository

import (
	"context"
	"fmt"

	"gorm.io/gorm"
)

// HealthRepository 声明健康检查需要的数据访问能力。
// 只说“需要什么”，不暴露 *gorm.DB，这样上层可以在测试里替换实现。
type HealthRepository interface {
	Ping(ctx context.Context) error
}

type healthRepository struct {
	db *gorm.DB
}

func NewHealthRepository(db *gorm.DB) HealthRepository {
	return &healthRepository{db: db}
}

// Ping 真正向数据库发起一次探活，而不是复用连接池里的空闲连接状态。
func (r *healthRepository) Ping(ctx context.Context) error {
	sqlDB, err := r.db.DB()
	if err != nil {
		return fmt.Errorf("get underlying sql.DB: %w", err)
	}

	if err := sqlDB.PingContext(ctx); err != nil {
		return fmt.Errorf("ping mysql: %w", err)
	}

	return nil
}

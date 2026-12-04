package handler

import (
	"context"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"github.com/yaotw718/knowledgeos_backend/internal/response"
)

const version = "0.1.0"

func Health(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		databaseStatus := "ok"

		sqlDB, err := db.DB()
		if err != nil {
			databaseStatus = "unavailable"
		} else {
			ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
			defer cancel()

			if err := sqlDB.PingContext(ctx); err != nil {
				databaseStatus = "unavailable"
			}
		}

		status := "ok"
		if databaseStatus != "ok" {
			status = "degraded"
		}

		response.Success(c, gin.H{
			"service":  "knowledgeos-backend",
			"status":   status,
			"version":  version,
			"database": databaseStatus,
		})
	}
}

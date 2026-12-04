package router

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"gorm.io/gorm"

	"github.com/yaotw718/knowledgeos_backend/internal/handler"
	"github.com/yaotw718/knowledgeos_backend/internal/middleware"
	"github.com/yaotw718/knowledgeos_backend/internal/response"
)

func New(db *gorm.DB, logger *zap.Logger) *gin.Engine {
	r := gin.New()
	r.Use(gin.Recovery())
	r.Use(middleware.RequestLogger(logger))

	v1 := r.Group("/api/v1")
	{
		v1.GET("/health", handler.Health(db))
	}

	r.NoRoute(func(c *gin.Context) {
		response.Error(c, http.StatusNotFound, 40400, "route not found")
	})

	return r
}

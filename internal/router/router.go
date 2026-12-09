package router

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"github.com/yaotw718/knowledgeos_backend/internal/handler"
	"github.com/yaotw718/knowledgeos_backend/internal/middleware"
	"github.com/yaotw718/knowledgeos_backend/internal/response"
)

// Deps 是路由层需要的已装配依赖。
// 用结构体传参，新增 handler 时不必反复改函数签名。
type Deps struct {
	Logger      *zap.Logger
	Health      *handler.HealthHandler
	Auth        *handler.AuthHandler
	User        *handler.UserHandler
	RequireAuth gin.HandlerFunc
}

func New(deps Deps) *gin.Engine {
	r := gin.New()

	// 顺序有意义：RequestID 必须在 Logger 之前，
	// 否则日志里拿不到本次请求的 ID。
	r.Use(gin.Recovery())
	r.Use(middleware.RequestID())
	r.Use(middleware.RequestLogger(deps.Logger))

	v1 := r.Group("/api/v1")
	{
		v1.GET("/health", deps.Health.Check)
		v1.POST("/auth/register", deps.Auth.Register)
		v1.POST("/auth/login", deps.Auth.Login)

		// 受保护路由统一挂在这个分组下，新接口不会再忘记加鉴权。
		authorized := v1.Group("")
		authorized.Use(deps.RequireAuth)
		authorized.GET("/users/me", deps.User.Me)
	}

	r.NoRoute(func(c *gin.Context) {
		response.Error(c, http.StatusNotFound, response.CodeNotFound, "route not found")
	})

	return r
}

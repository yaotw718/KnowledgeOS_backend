package middleware

import (
	"errors"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/yaotw718/knowledgeos_backend/internal/auth"
	"github.com/yaotw718/knowledgeos_backend/internal/response"
)

const userIDKey = "user_id"

// RequireAuth 只回答“你是谁”，不回答“你能不能访问这条资源”。
// 授权判断（workspace 归属、角色）留给 service —— 只有它拿得到业务数据。
func RequireAuth(tokens auth.TokenManager) gin.HandlerFunc {
	return func(c *gin.Context) {
		parts := strings.SplitN(c.GetHeader("Authorization"), " ", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") || strings.TrimSpace(parts[1]) == "" {
			response.Error(c, http.StatusUnauthorized, response.CodeUnauthorized, "authorization required")
			c.Abort()
			return
		}

		userID, err := tokens.Parse(strings.TrimSpace(parts[1]))
		if err != nil {
			// 过期与无效分开返回，前端才能决定“静默重登”还是“提示登录已过期”。
			if errors.Is(err, auth.ErrExpiredToken) {
				response.Error(c, http.StatusUnauthorized, response.CodeTokenExpired, "token expired")
			} else {
				response.Error(c, http.StatusUnauthorized, response.CodeUnauthorized, "invalid token")
			}

			c.Abort()
			return
		}

		c.Set(userIDKey, userID)
		c.Next()
	}
}

func UserID(c *gin.Context) (uint64, bool) {
	value, exists := c.Get(userIDKey)
	if !exists {
		return 0, false
	}

	userID, ok := value.(uint64)

	return userID, ok
}

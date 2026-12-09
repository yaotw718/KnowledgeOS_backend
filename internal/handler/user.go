package handler

import (
	"errors"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/yaotw718/knowledgeos_backend/internal/middleware"
	"github.com/yaotw718/knowledgeos_backend/internal/repository"
	"github.com/yaotw718/knowledgeos_backend/internal/response"
	"github.com/yaotw718/knowledgeos_backend/internal/service"
)

type UserHandler struct {
	auth service.AuthService
}

func NewUserHandler(authService service.AuthService) *UserHandler {
	return &UserHandler{auth: authService}
}

func (h *UserHandler) Me(c *gin.Context) {
	userID, ok := middleware.UserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, response.CodeUnauthorized, "authorization required")
		return
	}

	user, err := h.auth.GetUser(c.Request.Context(), userID)
	if err != nil {
		// token 签名有效但用户已被删除，等同认证失效，让前端重新登录。
		if errors.Is(err, repository.ErrUserNotFound) {
			response.Error(c, http.StatusUnauthorized, response.CodeUnauthorized, "invalid token")
			return
		}

		_ = c.Error(fmt.Errorf("get current user: %w", err))
		response.Error(c, http.StatusInternalServerError, response.CodeInternal, "internal server error")
		return
	}

	response.Success(c, toUserResponse(user))
}

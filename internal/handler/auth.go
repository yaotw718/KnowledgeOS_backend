package handler

import (
	"errors"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/yaotw718/knowledgeos_backend/internal/dto"
	"github.com/yaotw718/knowledgeos_backend/internal/model"
	"github.com/yaotw718/knowledgeos_backend/internal/response"
	"github.com/yaotw718/knowledgeos_backend/internal/service"
)

type AuthHandler struct {
	auth service.AuthService
}

func NewAuthHandler(authService service.AuthService) *AuthHandler {
	return &AuthHandler{auth: authService}
}

func (h *AuthHandler) Register(c *gin.Context) {
	var req dto.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, response.CodeInvalidRequest, "invalid request body")
		return
	}

	result, err := h.auth.Register(c.Request.Context(), req.Email, req.Password, req.Nickname)
	if err != nil {
		if respondPasswordFormatError(c, err) {
			return
		}

		if errors.Is(err, service.ErrEmailTaken) {
			response.Error(c, http.StatusConflict, response.CodeEmailTaken, "email already registered")
			return
		}

		// 交给 RequestLogger 统一记录，响应里不暴露内部错误。
		_ = c.Error(fmt.Errorf("register user: %w", err))
		response.Error(c, http.StatusInternalServerError, response.CodeInternal, "internal server error")
		return
	}

	response.JSON(c, http.StatusCreated, 0, "ok", toAuthResponse(result))
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req dto.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, response.CodeInvalidRequest, "invalid request body")
		return
	}

	result, err := h.auth.Login(c.Request.Context(), req.Email, req.Password)
	if err != nil {
		if respondPasswordFormatError(c, err) {
			return
		}

		if errors.Is(err, service.ErrInvalidCredentials) {
			response.Error(c, http.StatusUnauthorized, response.CodeInvalidCredentials, "invalid email or password")
			return
		}

		_ = c.Error(fmt.Errorf("login user: %w", err))
		response.Error(c, http.StatusInternalServerError, response.CodeInternal, "internal server error")
		return
	}

	response.Success(c, toAuthResponse(result))
}

// respondPasswordFormatError 把密码格式问题映射为 400 并返回已处理，
// 避免注册与登录两处重复写同一段 switch。
func respondPasswordFormatError(c *gin.Context, err error) bool {
	switch {
	case errors.Is(err, service.ErrPasswordPadding):
		response.Error(c, http.StatusBadRequest, response.CodePasswordPadding, "password must not start or end with whitespace")
		return true
	case errors.Is(err, service.ErrPasswordTooLong):
		response.Error(c, http.StatusBadRequest, response.CodePasswordTooLong, "password must not exceed 72 bytes")
		return true
	default:
		return false
	}
}

func toAuthResponse(result service.AuthResult) dto.AuthResponse {
	return dto.AuthResponse{
		User:      toUserResponse(result.User),
		Token:     result.Token,
		ExpiresAt: result.ExpiresAt,
	}
}

func toUserResponse(user *model.User) dto.UserResponse {
	return dto.UserResponse{
		ID:        user.ID,
		Email:     user.Email,
		Nickname:  user.Nickname,
		CreatedAt: user.CreatedAt,
	}
}

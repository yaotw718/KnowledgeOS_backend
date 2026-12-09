package dto

import "time"

type RegisterRequest struct {
	Email string `json:"email" binding:"required,email,max=255"`
	// max 在 validator 里按字符数计算，而 bcrypt 的上限是 72 字节，
	// 中文密码会被漏掉，因此长度与首尾空格都交给 service 按字节校验。
	Password string `json:"password" binding:"required,min=8"`
	Nickname string `json:"nickname" binding:"required,min=1,max=64"`
}

type LoginRequest struct {
	Email    string `json:"email" binding:"required,email,max=255"`
	Password string `json:"password" binding:"required"`
}

// UserResponse 是对外的用户结构，只有明确允许暴露的字段。
// model.User 永远不直接返回，避免 PasswordHash 泄漏。
type UserResponse struct {
	ID        uint64    `json:"id"`
	Email     string    `json:"email"`
	Nickname  string    `json:"nickname"`
	CreatedAt time.Time `json:"created_at"`
}

type AuthResponse struct {
	User      UserResponse `json:"user"`
	Token     string       `json:"token"`
	ExpiresAt time.Time    `json:"expires_at"`
}

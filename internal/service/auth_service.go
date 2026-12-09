package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"

	"github.com/yaotw718/knowledgeos_backend/internal/auth"
	"github.com/yaotw718/knowledgeos_backend/internal/model"
	"github.com/yaotw718/knowledgeos_backend/internal/repository"
)

const (
	// bcryptCost 12 单次约 200ms，足以拖慢离线爆破，而用户几乎无感。
	bcryptCost = 12

	// maxPasswordBytes 是 bcrypt 的硬上限，超出会直接报错而不是截断。
	maxPasswordBytes = 72

	personalWorkspaceType = "personal"
	ownerRole             = "owner"
)

// 用户不存在时也跑一次 bcrypt 比较，让两种失败路径耗时接近，
// 避免通过响应时间判断某个邮箱是否注册过。这是 cost 12 的合法占位哈希。
const dummyPasswordHash = "$2a$12$CvWxKmxgFoHmA2i/KdNuru1HRzu5yqeaBzlYYNArhWBIB0tJoWCSC"

var (
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrEmailTaken         = errors.New("email already registered")
	ErrPasswordPadding    = errors.New("password must not start or end with whitespace")
	ErrPasswordTooLong    = errors.New("password must not exceed 72 bytes")
)

type AuthResult struct {
	User      *model.User
	Token     string
	ExpiresAt time.Time
}

type AuthService interface {
	Register(ctx context.Context, email, password, nickname string) (AuthResult, error)
	Login(ctx context.Context, email, password string) (AuthResult, error)
	GetUser(ctx context.Context, userID uint64) (*model.User, error)
}

type authService struct {
	users  repository.UserRepository
	tokens auth.TokenManager
}

func NewAuthService(users repository.UserRepository, tokens auth.TokenManager) AuthService {
	return &authService{
		users:  users,
		tokens: tokens,
	}
}

func (s *authService) Register(ctx context.Context, email string, password string, nickname string) (AuthResult, error) {
	if err := validatePassword(password); err != nil {
		return AuthResult{}, err
	}

	nickname = strings.TrimSpace(nickname)

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcryptCost)
	if err != nil {
		return AuthResult{}, fmt.Errorf("hash password: %w", err)
	}

	user := &model.User{
		Email:        normalizeEmail(email),
		PasswordHash: string(hash),
		Nickname:     nickname,
	}

	workspace := &model.Workspace{
		Name: nickname + " 的空间",
		Type: personalWorkspaceType,
	}

	member := &model.WorkspaceMember{Role: ownerRole}

	if err := s.users.RegisterUser(ctx, user, workspace, member); err != nil {
		if errors.Is(err, repository.ErrEmailConflict) {
			return AuthResult{}, ErrEmailTaken
		}

		return AuthResult{}, err
	}

	return s.issue(user)
}

func (s *authService) Login(ctx context.Context, email string, password string) (AuthResult, error) {
	// 格式问题先于身份校验返回，让"多打了一个空格"能被明确告知，
	// 而不是笼统地报凭据错误。该判断与账号是否存在无关，不构成用户枚举。
	if err := validatePassword(password); err != nil {
		return AuthResult{}, err
	}

	user, findErr := s.users.FindByEmail(ctx, normalizeEmail(email))
	if findErr != nil && !errors.Is(findErr, repository.ErrUserNotFound) {
		return AuthResult{}, findErr
	}

	hash := []byte(dummyPasswordHash)
	if user != nil {
		hash = []byte(user.PasswordHash)
	}

	// 邮箱不存在与密码错误返回同一错误，不给出可用于枚举的差异。
	if err := bcrypt.CompareHashAndPassword(hash, []byte(password)); err != nil || user == nil {
		return AuthResult{}, ErrInvalidCredentials
	}

	return s.issue(user)
}

func (s *authService) GetUser(ctx context.Context, userID uint64) (*model.User, error) {
	return s.users.FindByID(ctx, userID)
}

func (s *authService) issue(user *model.User) (AuthResult, error) {
	token, expiresAt, err := s.tokens.Issue(user.ID)
	if err != nil {
		return AuthResult{}, err
	}

	return AuthResult{
		User:      user,
		Token:     token,
		ExpiresAt: expiresAt,
	}, nil
}

// validatePassword 只做格式判断，绝不修改原值。
// 密码不做 trim：静默改写用户输入，会让"我明明设的就是这个密码"变成无法自查的问题，
// 也会让 " abc123" 与 "abc123" 被合并成同一个密码。
func validatePassword(password string) error {
	if password != strings.TrimSpace(password) {
		return ErrPasswordPadding
	}

	if len(password) > maxPasswordBytes {
		return ErrPasswordTooLong
	}

	return nil
}

func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

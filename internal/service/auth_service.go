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

	personalWorkspaceType = "personal"
	ownerRole             = "owner"
)

// 用户不存在时也跑一次 bcrypt 比较，让两种失败路径耗时接近，
// 避免通过响应时间判断某个邮箱是否注册过。这是 cost 12 的合法占位哈希。
const dummyPasswordHash = "$2a$12$CvWxKmxgFoHmA2i/KdNuru1HRzu5yqeaBzlYYNArhWBIB0tJoWCSC"

var (
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrEmailTaken         = errors.New("email already registered")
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

func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

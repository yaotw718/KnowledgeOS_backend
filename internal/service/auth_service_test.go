package service

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/yaotw718/knowledgeos_backend/internal/model"
	"github.com/yaotw718/knowledgeos_backend/internal/repository"
)

type fakeUserRepository struct {
	users     map[string]*model.User
	nextID    uint64
	findErr   error
	workspace *model.Workspace
	member    *model.WorkspaceMember
}

func newFakeUserRepository() *fakeUserRepository {
	return &fakeUserRepository{users: map[string]*model.User{}}
}

func (f *fakeUserRepository) FindByEmail(_ context.Context, email string) (*model.User, error) {
	if f.findErr != nil {
		return nil, f.findErr
	}

	user, exists := f.users[email]
	if !exists {
		return nil, repository.ErrUserNotFound
	}

	return user, nil
}

func (f *fakeUserRepository) FindByID(_ context.Context, id uint64) (*model.User, error) {
	if f.findErr != nil {
		return nil, f.findErr
	}

	for _, user := range f.users {
		if user.ID == id {
			return user, nil
		}
	}

	return nil, repository.ErrUserNotFound
}

func (f *fakeUserRepository) RegisterUser(_ context.Context, user *model.User, workspace *model.Workspace, member *model.WorkspaceMember) error {
	if _, exists := f.users[user.Email]; exists {
		return repository.ErrEmailConflict
	}

	f.nextID++
	user.ID = f.nextID
	f.users[user.Email] = user

	workspace.ID = f.nextID
	workspace.OwnerID = user.ID
	f.workspace = workspace

	member.WorkspaceID = workspace.ID
	member.UserID = user.ID
	f.member = member

	return nil
}

type fakeTokenManager struct {
	issueErr error
}

func (f fakeTokenManager) Issue(userID uint64) (string, time.Time, error) {
	if f.issueErr != nil {
		return "", time.Time{}, f.issueErr
	}

	return "token-" + strconv.FormatUint(userID, 10), time.Now().Add(time.Hour), nil
}

func (f fakeTokenManager) Parse(raw string) (uint64, error) {
	id, err := strconv.ParseUint(strings.TrimPrefix(raw, "token-"), 10, 64)

	return id, err
}

func TestRegisterCreatesUserWorkspaceAndMember(t *testing.T) {
	repo := newFakeUserRepository()
	svc := NewAuthService(repo, fakeTokenManager{})

	result, err := svc.Register(context.Background(), "  Foo@Example.COM ", "password123", " 小明 ")
	if err != nil {
		t.Fatalf("register: %v", err)
	}

	if result.User.Email != "foo@example.com" {
		t.Fatalf("expected normalized email, got %q", result.User.Email)
	}

	if result.User.Nickname != "小明" {
		t.Fatalf("expected trimmed nickname, got %q", result.User.Nickname)
	}

	if !strings.HasPrefix(result.User.PasswordHash, "$2a$12$") {
		t.Fatalf("expected bcrypt cost 12 hash, got %q", result.User.PasswordHash)
	}

	if result.User.PasswordHash == "password123" {
		t.Fatal("password must not be stored in plain text")
	}

	if result.Token != "token-1" {
		t.Fatalf("expected token for user 1, got %q", result.Token)
	}

	if repo.workspace.Type != personalWorkspaceType {
		t.Fatalf("expected personal workspace, got %q", repo.workspace.Type)
	}

	if repo.workspace.OwnerID != result.User.ID {
		t.Fatalf("expected workspace owner %d, got %d", result.User.ID, repo.workspace.OwnerID)
	}

	if repo.member.WorkspaceID != repo.workspace.ID || repo.member.WorkspaceID == 0 {
		t.Fatalf("member must bind to the created workspace: %+v", repo.member)
	}

	if repo.member.UserID != result.User.ID {
		t.Fatalf("expected member user %d, got %d", result.User.ID, repo.member.UserID)
	}

	if repo.member.Role != ownerRole {
		t.Fatalf("expected owner role, got %q", repo.member.Role)
	}
}

func TestRegisterRejectsDuplicateEmail(t *testing.T) {
	repo := newFakeUserRepository()
	svc := NewAuthService(repo, fakeTokenManager{})

	if _, err := svc.Register(context.Background(), "dup@example.com", "password123", "A"); err != nil {
		t.Fatalf("first register: %v", err)
	}

	_, err := svc.Register(context.Background(), "dup@example.com", "password456", "B")
	if !errors.Is(err, ErrEmailTaken) {
		t.Fatalf("expected ErrEmailTaken, got %v", err)
	}
}

func TestLogin(t *testing.T) {
	tests := []struct {
		name     string
		email    string
		password string
		wantErr  error
	}{
		{
			name:     "correct credentials",
			email:    "user@example.com",
			password: "password123",
		},
		{
			name:     "wrong password",
			email:    "user@example.com",
			password: "wrong-password",
			wantErr:  ErrInvalidCredentials,
		},
		{
			name:     "unknown email",
			email:    "nobody@example.com",
			password: "password123",
			wantErr:  ErrInvalidCredentials,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := newFakeUserRepository()
			svc := NewAuthService(repo, fakeTokenManager{})

			if _, err := svc.Register(context.Background(), "user@example.com", "password123", "User"); err != nil {
				t.Fatalf("seed register: %v", err)
			}

			result, err := svc.Login(context.Background(), tt.email, tt.password)

			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("expected %v, got %v", tt.wantErr, err)
				}

				return
			}

			if err != nil {
				t.Fatalf("login: %v", err)
			}

			if result.Token == "" {
				t.Fatal("expected a token")
			}
		})
	}
}

func TestLoginIsCaseInsensitiveOnEmail(t *testing.T) {
	repo := newFakeUserRepository()
	svc := NewAuthService(repo, fakeTokenManager{})

	if _, err := svc.Register(context.Background(), "user@example.com", "password123", "User"); err != nil {
		t.Fatalf("register: %v", err)
	}

	if _, err := svc.Login(context.Background(), "USER@Example.com", "password123"); err != nil {
		t.Fatalf("expected login to succeed, got %v", err)
	}
}

func TestGetUser(t *testing.T) {
	repo := newFakeUserRepository()
	svc := NewAuthService(repo, fakeTokenManager{})

	registered, err := svc.Register(context.Background(), "user@example.com", "password123", "User")
	if err != nil {
		t.Fatalf("register: %v", err)
	}

	user, err := svc.GetUser(context.Background(), registered.User.ID)
	if err != nil {
		t.Fatalf("get user: %v", err)
	}

	if user.Email != "user@example.com" {
		t.Fatalf("unexpected user: %+v", user)
	}

	if _, err := svc.GetUser(context.Background(), 9999); !errors.Is(err, repository.ErrUserNotFound) {
		t.Fatalf("expected ErrUserNotFound, got %v", err)
	}
}

func TestValidatePassword(t *testing.T) {
	tests := []struct {
		name     string
		password string
		wantErr  error
	}{
		{name: "plain password", password: "password123"},
		{name: "inner space is preserved", password: "pass word 123"},
		{name: "leading space", password: " password123", wantErr: ErrPasswordPadding},
		{name: "trailing space", password: "password123 ", wantErr: ErrPasswordPadding},
		{name: "trailing tab", password: "password123\t", wantErr: ErrPasswordPadding},
		{name: "72 bytes is allowed", password: strings.Repeat("a", 72)},
		{name: "73 bytes is rejected", password: strings.Repeat("a", 73), wantErr: ErrPasswordTooLong},
		// validator 的 max 按字符数计算会放过这个值，bcrypt 会拒绝，所以按字节判断。
		{name: "25 chinese chars are 75 bytes", password: strings.Repeat("密", 25), wantErr: ErrPasswordTooLong},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validatePassword(tt.password)

			if tt.wantErr == nil {
				if err != nil {
					t.Fatalf("expected no error, got %v", err)
				}

				return
			}

			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("expected %v, got %v", tt.wantErr, err)
			}
		})
	}
}

func TestRegisterRejectsPaddedPassword(t *testing.T) {
	repo := newFakeUserRepository()
	svc := NewAuthService(repo, fakeTokenManager{})

	_, err := svc.Register(context.Background(), "pad@example.com", " password123", "User")
	if !errors.Is(err, ErrPasswordPadding) {
		t.Fatalf("expected ErrPasswordPadding, got %v", err)
	}

	if len(repo.users) != 0 {
		t.Fatalf("no user should be created, got %d", len(repo.users))
	}
}

func TestLoginRejectsPaddedPasswordBeforeCredentialCheck(t *testing.T) {
	repo := newFakeUserRepository()
	svc := NewAuthService(repo, fakeTokenManager{})

	if _, err := svc.Register(context.Background(), "user@example.com", "password123", "User"); err != nil {
		t.Fatalf("register: %v", err)
	}

	// 多打一个空格应被明确告知是格式问题，而不是笼统的凭据错误。
	_, err := svc.Login(context.Background(), "user@example.com", "password123 ")
	if !errors.Is(err, ErrPasswordPadding) {
		t.Fatalf("expected ErrPasswordPadding, got %v", err)
	}

	// 账号不存在时也返回同样的格式错误，不构成用户枚举。
	_, err = svc.Login(context.Background(), "nobody@example.com", "password123 ")
	if !errors.Is(err, ErrPasswordPadding) {
		t.Fatalf("expected ErrPasswordPadding for unknown email, got %v", err)
	}
}

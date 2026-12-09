package auth

import (
	"errors"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const testSecret = "0123456789abcdef0123456789abcdef"

func TestIssueAndParse(t *testing.T) {
	manager := NewTokenManager(testSecret, time.Hour)

	token, expiresAt, err := manager.Issue(42)
	if err != nil {
		t.Fatalf("issue token: %v", err)
	}

	if !expiresAt.After(time.Now()) {
		t.Fatalf("expected expiry in the future, got %v", expiresAt)
	}

	userID, err := manager.Parse(token)
	if err != nil {
		t.Fatalf("parse token: %v", err)
	}

	if userID != 42 {
		t.Fatalf("expected user id 42, got %d", userID)
	}
}

func TestParseRejectsTamperedToken(t *testing.T) {
	manager := NewTokenManager(testSecret, time.Hour)

	token, _, err := manager.Issue(1)
	if err != nil {
		t.Fatalf("issue token: %v", err)
	}

	tampered := token[:len(token)-2] + "xx"

	if _, err := manager.Parse(tampered); !errors.Is(err, ErrInvalidToken) {
		t.Fatalf("expected ErrInvalidToken, got %v", err)
	}
}

func TestParseRejectsExpiredToken(t *testing.T) {
	// 负 TTL 直接签出一个已过期的 token，避免测试里 sleep。
	manager := NewTokenManager(testSecret, -time.Minute)

	token, _, err := manager.Issue(1)
	if err != nil {
		t.Fatalf("issue token: %v", err)
	}

	if _, err := manager.Parse(token); !errors.Is(err, ErrExpiredToken) {
		t.Fatalf("expected ErrExpiredToken, got %v", err)
	}
}

func TestParseRejectsTokenFromOtherSecret(t *testing.T) {
	issuer := NewTokenManager(testSecret, time.Hour)
	verifier := NewTokenManager("ffffffffffffffffffffffffffffffff", time.Hour)

	token, _, err := issuer.Issue(1)
	if err != nil {
		t.Fatalf("issue token: %v", err)
	}

	if _, err := verifier.Parse(token); !errors.Is(err, ErrInvalidToken) {
		t.Fatalf("expected ErrInvalidToken, got %v", err)
	}
}

// 攻击者把 alg 改成 none 试图跳过验签，必须被 WithValidMethods 拦住。
func TestParseRejectsNoneAlgorithm(t *testing.T) {
	manager := NewTokenManager(testSecret, time.Hour)

	claims := jwt.RegisteredClaims{
		Subject:   "1",
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
	}

	unsigned, err := jwt.NewWithClaims(jwt.SigningMethodNone, claims).SignedString(jwt.UnsafeAllowNoneSignatureType)
	if err != nil {
		t.Fatalf("build none token: %v", err)
	}

	if _, err := manager.Parse(unsigned); !errors.Is(err, ErrInvalidToken) {
		t.Fatalf("expected ErrInvalidToken for alg=none, got %v", err)
	}
}

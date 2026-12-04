package config

import "testing"

func TestGetEnv(t *testing.T) {
	t.Setenv("KNOWLEDGEOS_TEST_VALUE", "configured")

	if got := getEnv("KNOWLEDGEOS_TEST_VALUE", "fallback"); got != "configured" {
		t.Fatalf("expected configured value, got %q", got)
	}

	if got := getEnv("KNOWLEDGEOS_TEST_MISSING", "fallback"); got != "fallback" {
		t.Fatalf("expected fallback value, got %q", got)
	}
}

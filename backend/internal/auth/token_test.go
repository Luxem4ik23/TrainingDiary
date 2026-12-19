package auth

import (
	"strings"
	"testing"
	"time"
)

func TestIssueAndParse(t *testing.T) {
	secret := []byte("a-long-test-secret-with-at-least-32-bytes")
	token, err := Issue("00000000-0000-4000-8000-000000000001", secret, time.Minute)
	if err != nil {
		t.Fatalf("Issue() error = %v", err)
	}
	got, err := Parse(token, secret)
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}
	if got != "00000000-0000-4000-8000-000000000001" {
		t.Fatalf("Parse() user id = %q", got)
	}
}

func TestParseRejectsTamperedToken(t *testing.T) {
	secret := []byte("a-long-test-secret-with-at-least-32-bytes")
	token, err := Issue("user-id", secret, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Parse(token+"x", secret); err == nil {
		t.Fatal("Parse() accepted a tampered token")
	}
	parts := strings.Split(token, ".")
	if _, err := Parse(strings.Join(parts[:2], ".")+".bad", secret); err == nil {
		t.Fatal("Parse() accepted an invalid signature")
	}
}

func TestParseRejectsExpiredToken(t *testing.T) {
	secret := []byte("a-long-test-secret-with-at-least-32-bytes")
	token, err := Issue("user-id", secret, -time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Parse(token, secret); err == nil {
		t.Fatal("Parse() accepted an expired token")
	}
}

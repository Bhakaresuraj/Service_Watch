package utils

import (
	"net"
	"testing"
	"time"
)

func TestIsBlockedIP(t *testing.T) {
	blocked := []string{"127.0.0.1", "10.0.0.5", "192.168.1.10", "172.16.0.1", "169.254.169.254", "::1", "0.0.0.0"}
	allowed := []string{"8.8.8.8", "1.1.1.1", "93.184.216.34"}

	for _, s := range blocked {
		if !IsBlockedIP(net.ParseIP(s)) {
			t.Errorf("%s should be blocked", s)
		}
	}
	for _, s := range allowed {
		if IsBlockedIP(net.ParseIP(s)) {
			t.Errorf("%s should be allowed", s)
		}
	}
}

func TestValidateServiceURL(t *testing.T) {
	tests := []struct {
		url          string
		allowPrivate bool
		wantErr      bool
	}{
		{"https://example.com", false, false},
		{"http://example.com/health?x=1", false, false},
		{"ftp://example.com", false, true},
		{"example.com", false, true},
		{"http://", false, true},
		{"http://localhost:3000", false, true},
		{"http://127.0.0.1:9000", false, true},
		{"http://169.254.169.254/latest/meta-data", false, true},
		{"http://192.168.0.1", false, true},
		{"http://localhost:3000", true, false},
	}

	for _, tt := range tests {
		err := ValidateServiceURL(tt.url, tt.allowPrivate)
		if (err != nil) != tt.wantErr {
			t.Errorf("ValidateServiceURL(%q, %v) error = %v, wantErr %v", tt.url, tt.allowPrivate, err, tt.wantErr)
		}
	}
}

func TestValidateEmail(t *testing.T) {
	if err := ValidateEmail("user@example.com"); err != nil {
		t.Errorf("valid email rejected: %v", err)
	}
	for _, bad := range []string{"", "user", "user@", "@example.com", "User <user@example.com>"} {
		if err := ValidateEmail(bad); err == nil {
			t.Errorf("%q should be invalid", bad)
		}
	}
}

func TestPasswordHashing(t *testing.T) {
	hash, err := HashPassword("secret123")
	if err != nil {
		t.Fatal(err)
	}
	if hash == "secret123" {
		t.Fatal("password must not be stored in plain text")
	}
	if !CheckPassword(hash, "secret123") {
		t.Error("correct password should match")
	}
	if CheckPassword(hash, "wrong") {
		t.Error("wrong password should not match")
	}
}

func TestJWT(t *testing.T) {
	secret := "a-test-secret-long-enough"

	token, err := GenerateToken("user-1", secret, time.Hour)
	if err != nil {
		t.Fatal(err)
	}

	id, err := ParseToken(token, secret)
	if err != nil || id != "user-1" {
		t.Errorf("ParseToken = %q, %v", id, err)
	}

	if _, err := ParseToken(token, "different-secret-value"); err == nil {
		t.Error("token signed with another secret must be rejected")
	}

	expired, _ := GenerateToken("user-1", secret, -time.Minute)
	if _, err := ParseToken(expired, secret); err == nil {
		t.Error("expired token must be rejected")
	}

	if _, err := ParseToken("not.a.token", secret); err == nil {
		t.Error("garbage token must be rejected")
	}
}

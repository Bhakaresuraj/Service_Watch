package utils

import (
	"errors"
	"net"
	"net/mail"
	"net/url"
	"strings"
)

// ValidateEmail checks that the text looks like an email address.
func ValidateEmail(email string) error {
	parsed, err := mail.ParseAddress(email)
	if err != nil || parsed.Address != email {
		return errors.New("email address is not valid")
	}
	return nil
}

// ValidateServiceURL checks that a monitoring target is a safe http(s) URL.
// allowPrivate=true is only meant for local development.
func ValidateServiceURL(raw string, allowPrivate bool) error {
	u, err := url.Parse(raw)
	if err != nil {
		return errors.New("url is not valid")
	}

	if u.Scheme != "http" && u.Scheme != "https" {
		return errors.New("url must start with http:// or https://")
	}

	host := u.Hostname()
	if host == "" {
		return errors.New("url must contain a host name")
	}

	if allowPrivate {
		return nil
	}

	lower := strings.ToLower(host)
	if lower == "localhost" || strings.HasSuffix(lower, ".localhost") {
		return errors.New("localhost cannot be monitored")
	}

	// If the host is a raw IP address, check it right away.
	// Host names are checked again at connection time by the checker.
	if ip := net.ParseIP(host); ip != nil && IsBlockedIP(ip) {
		return errors.New("private or internal addresses cannot be monitored")
	}

	return nil
}

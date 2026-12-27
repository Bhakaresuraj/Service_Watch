package monitoring

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"syscall"
	"time"

	"github.com/Bhakaresuraj/Service_Watch/Server/internal/models"
	"github.com/Bhakaresuraj/Service_Watch/Server/internal/utils"
)

// Result is the outcome of one health check.
type Result struct {
	Status         string // "UP" or "DOWN"
	HTTPStatusCode *int
	ResponseTimeMs int64
	ErrorMessage   string
}

// Checker sends HTTP requests to the monitored services.
type Checker struct {
	transport *http.Transport
}

// NewChecker creates a checker. When allowPrivate is false, connections to
// private/internal IP addresses are refused (SSRF protection).
func NewChecker(allowPrivate bool) *Checker {
	dialer := &net.Dialer{
		Timeout: 10 * time.Second,
		// Control runs right before the connection is made, after DNS has
		// been resolved. Checking here also protects against DNS tricks and
		// redirects to internal addresses.
		Control: func(network, address string, _ syscall.RawConn) error {
			if allowPrivate {
				return nil
			}

			host, _, err := net.SplitHostPort(address)
			if err != nil {
				return err
			}

			ip := net.ParseIP(host)
			if ip == nil || utils.IsBlockedIP(ip) {
				return fmt.Errorf("blocked: %s is a private or internal address", host)
			}
			return nil
		},
	}

	return &Checker{
		transport: &http.Transport{
			Proxy:               nil, // never go through a proxy (it would bypass our check)
			DialContext:         dialer.DialContext,
			TLSHandshakeTimeout: 10 * time.Second,
			MaxIdleConns:        100,
			IdleConnTimeout:     60 * time.Second,
		},
	}
}

// Check calls the service URL once and reports UP or DOWN.
// A response with status 200-399 is UP. Anything else is DOWN.
func (c *Checker) Check(ctx context.Context, svc models.Service) Result {
	timeout := time.Duration(svc.TimeoutSeconds) * time.Second

	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, svc.URL, nil)
	if err != nil {
		return Result{Status: "DOWN", ErrorMessage: "invalid request: " + err.Error()}
	}
	req.Header.Set("User-Agent", "ServiceWatch/1.0 (health check)")

	client := &http.Client{
		Transport: c.transport,
		Timeout:   timeout,
		// Follow at most 5 redirects.
		CheckRedirect: func(_ *http.Request, via []*http.Request) error {
			if len(via) >= 5 {
				return fmt.Errorf("stopped after 5 redirects")
			}
			return nil
		},
	}

	start := time.Now()
	resp, err := client.Do(req)
	elapsed := time.Since(start).Milliseconds()

	if err != nil {
		return Result{Status: "DOWN", ResponseTimeMs: elapsed, ErrorMessage: shortError(err)}
	}
	defer resp.Body.Close()

	code := resp.StatusCode
	result := Result{Status: "UP", HTTPStatusCode: &code, ResponseTimeMs: elapsed}

	if code < 200 || code >= 400 {
		result.Status = "DOWN"
		result.ErrorMessage = fmt.Sprintf("unexpected HTTP status %d", code)
	}

	return result
}

// shortError makes common network errors easier to read.
func shortError(err error) string {
	if ne, ok := err.(net.Error); ok && ne.Timeout() {
		return "request timed out"
	}
	msg := err.Error()
	if len(msg) > 300 {
		msg = msg[:300]
	}
	return msg
}

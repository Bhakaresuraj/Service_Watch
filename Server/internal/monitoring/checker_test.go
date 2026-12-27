package monitoring

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Bhakaresuraj/Service_Watch/Server/internal/models"
)

func newService(url string) models.Service {
	return models.Service{URL: url, TimeoutSeconds: 1}
}

func TestCheckerUp(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	// httptest listens on 127.0.0.1, so we must allow private targets here.
	res := NewChecker(true).Check(context.Background(), newService(srv.URL))

	if res.Status != "UP" || res.HTTPStatusCode == nil || *res.HTTPStatusCode != 200 {
		t.Errorf("expected UP/200, got %+v", res)
	}
}

func TestCheckerServerError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	res := NewChecker(true).Check(context.Background(), newService(srv.URL))

	if res.Status != "DOWN" || res.ErrorMessage == "" {
		t.Errorf("expected DOWN with error message, got %+v", res)
	}
}

func TestCheckerTimeout(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(2 * time.Second)
	}))
	defer srv.Close()

	res := NewChecker(true).Check(context.Background(), newService(srv.URL))

	if res.Status != "DOWN" {
		t.Errorf("expected DOWN on timeout, got %+v", res)
	}
}

// The most important security test: private addresses are refused.
func TestCheckerBlocksPrivateAddresses(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	res := NewChecker(false).Check(context.Background(), newService(srv.URL))

	if res.Status != "DOWN" || !strings.Contains(res.ErrorMessage, "blocked") {
		t.Errorf("private address must be blocked, got %+v", res)
	}
}

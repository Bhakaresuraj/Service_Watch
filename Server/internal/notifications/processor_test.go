package notifications

import (
	"strings"
	"testing"
	"time"

	"github.com/Bhakaresuraj/Service_Watch/Server/internal/models"
)

func TestBuildEmail(t *testing.T) {
	start := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	end := start.Add(5 * time.Minute)
	desc := "Last error: timeout"

	data := models.NotificationEmailData{
		Type: "DOWN", UserName: "Suraj", ServiceName: "My API",
		ServiceURL: "https://api.example.com", IncidentStart: start, Description: &desc,
	}

	subject, body := BuildEmail(data, "http://localhost:5173")
	if !strings.Contains(subject, "DOWN") || !strings.Contains(body, "My API") ||
		!strings.Contains(body, "timeout") || !strings.Contains(body, "http://localhost:5173/incidents") {
		t.Errorf("unexpected DOWN email:\n%s\n%s", subject, body)
	}

	data.Type = "RECOVERY"
	data.IncidentEnd = &end

	subject, body = BuildEmail(data, "http://localhost:5173")
	if !strings.Contains(subject, "RECOVERED") || !strings.Contains(body, "Recovered") {
		t.Errorf("unexpected RECOVERY email:\n%s\n%s", subject, body)
	}
}

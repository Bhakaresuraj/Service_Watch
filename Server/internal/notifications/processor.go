package notifications

import (
	"context"
	"fmt"
	"log"
	"time"
	"html"

	"github.com/Bhakaresuraj/Service_Watch/Server/internal/models"
	"github.com/Bhakaresuraj/Service_Watch/Server/internal/repositories"
)

// Processor is the Notification Engine from the architecture diagram:
//
//	fetch pending -> send email -> retry with backoff -> update status
type Processor struct {
	repo        *repositories.NotificationRepository
	mailer      Mailer
	pollEvery   time.Duration
	frontendURL string
}

func NewProcessor(
	repo *repositories.NotificationRepository,
	mailer Mailer,
	pollSeconds int,
	frontendURL string,
) *Processor {
	return &Processor{
		repo:        repo,
		mailer:      mailer,
		pollEvery:   time.Duration(pollSeconds) * time.Second,
		frontendURL: frontendURL,
	}
}

// Run checks for pending notifications regularly until ctx is cancelled.
func (p *Processor) Run(ctx context.Context) {
	log.Printf("notification engine started (polling every %s)", p.pollEvery)

	ticker := time.NewTicker(p.pollEvery)
	defer ticker.Stop()

	for {
		p.processBatch(ctx)

		select {
		case <-ctx.Done():
			log.Println("notification engine stopped")
			return
		case <-ticker.C:
		}
	}
}

func (p *Processor) processBatch(ctx context.Context) {
	pending, err := p.repo.GetPendingNotifications(ctx, 20)
	if err != nil {
		if ctx.Err() == nil {
			log.Printf("notifications: %v", err)
		}
		return
	}

	for _, n := range pending {
		if ctx.Err() != nil {
			return
		}
		p.send(ctx, n)
	}
}

// send delivers one notification and records the result.
// Replace the body of send():
func (p *Processor) send(ctx context.Context, n models.Notification) {
	data, err := p.repo.GetNotificationEmailData(ctx, n.ID)
	if err != nil {
		_ = p.repo.MarkNotificationFailed(ctx, n.ID, err.Error())
		return
	}

	subject, textBody := BuildEmail(*data, p.frontendURL)
	htmlBody := BuildEmailHTML(*data, p.frontendURL)

	var sendErr error
	if hm, ok := p.mailer.(HTMLMailer); ok {
		sendErr = hm.SendHTML(data.UserEmail, subject, textBody, htmlBody)
	} else {
		sendErr = p.mailer.Send(data.UserEmail, subject, textBody)
	}
	if sendErr != nil {
		p.handleFailure(ctx, n, sendErr)
		return
	}

	if err := p.repo.MarkNotificationSent(ctx, n.ID); err != nil {
		log.Printf("notification %s: could not mark as sent: %v", n.ID, err)
		return
	}

	log.Printf("notification %s (%s) sent to %s", n.ID, n.Type, data.UserEmail)
}

// handleFailure retries with exponential backoff (1 min, 2 min, 4 min...)
// and finally marks the notification as FAILED.
func (p *Processor) handleFailure(ctx context.Context, n models.Notification, sendErr error) {
	log.Printf("notification %s: send failed: %v", n.ID, sendErr)

	if n.RetryCount+1 >= n.MaxRetries {
		_ = p.repo.MarkNotificationFailed(ctx, n.ID, sendErr.Error())
		return
	}

	delay := time.Minute * time.Duration(1<<n.RetryCount)
	next := time.Now().Add(delay)

	if err := p.repo.ScheduleNotificationRetry(ctx, n.ID, &next, sendErr.Error()); err != nil {
		log.Printf("notification %s: could not schedule retry: %v", n.ID, err)
	}
}

// BuildEmail creates the subject and text of an alert email.
func BuildEmail(d models.NotificationEmailData, frontendURL string) (subject, body string) {
	const timeFormat = "02 Jan 2006, 15:04 MST"

	if d.Type == "RECOVERY" {
		subject = fmt.Sprintf("[ServiceWatch] RECOVERED: %s is back UP", d.ServiceName)

		resolved := "just now"
		if d.IncidentEnd != nil {
			resolved = d.IncidentEnd.Format(timeFormat)
		}

		body = fmt.Sprintf(`Hello %s,

Good news! Your service is working again.

Service:    %s
URL:        %s
Down since: %s
Recovered:  %s

View details: %s/incidents

- ServiceWatch`, d.UserName, d.ServiceName, d.ServiceURL,
			d.IncidentStart.Format(timeFormat), resolved, frontendURL)

		return subject, body
	}

	subject = fmt.Sprintf("[ServiceWatch] ALERT: %s is DOWN", d.ServiceName)

	reason := ""
	if d.Description != nil {
		reason = "\nDetails:    " + *d.Description
	}

	body = fmt.Sprintf(`Hello %s,

ServiceWatch detected that your service is DOWN.

Service:    %s
URL:        %s
Started:    %s%s

View details: %s/incidents

- ServiceWatch`, d.UserName, d.ServiceName, d.ServiceURL,
		d.IncidentStart.Format(timeFormat), reason, frontendURL)

	return subject, body
}
func formatDowntime(start time.Time, end *time.Time) string {
	if end == nil {
		return "ongoing"
	}
	d := end.Sub(start).Round(time.Second)
	if d < time.Minute {
		return fmt.Sprintf("%ds", int(d.Seconds()))
	}
	if d < time.Hour {
		return fmt.Sprintf("%dm %ds", int(d.Minutes()), int(d.Seconds())%60)
	}
	return fmt.Sprintf("%dh %dm", int(d.Hours()), int(d.Minutes())%60)
}

// BuildEmailHTML builds a styled HTML alert email with health-check and ML details.
func BuildEmailHTML(d models.NotificationEmailData, frontendURL string) string {
	const timeFormat = "02 Jan 2006, 15:04 MST"
	esc := html.EscapeString

	accent := "#ef4444"
	badgeText := "SERVICE DOWN"
	heading := fmt.Sprintf("%s is DOWN", esc(d.ServiceName))
	if d.Type == "RECOVERY" {
		accent = "#22c55e"
		badgeText = "RECOVERED"
		heading = fmt.Sprintf("%s is back UP", esc(d.ServiceName))
	}

	rows := fmt.Sprintf(
		`<tr><td style="padding:8px;color:#64748b;">Service</td><td style="padding:8px;"><strong>%s</strong></td></tr>
		 <tr><td style="padding:8px;color:#64748b;">URL</td><td style="padding:8px;"><a href="%s">%s</a></td></tr>
		 <tr><td style="padding:8px;color:#64748b;">Started</td><td style="padding:8px;">%s</td></tr>`,
		esc(d.ServiceName), esc(d.ServiceURL), esc(d.ServiceURL), d.IncidentStart.Format(timeFormat),
	)

	if d.Type == "RECOVERY" && d.IncidentEnd != nil {
		rows += fmt.Sprintf(
			`<tr><td style="padding:8px;color:#64748b;">Recovered</td><td style="padding:8px;">%s</td></tr>
			 <tr><td style="padding:8px;color:#64748b;">Downtime</td><td style="padding:8px;"><strong>%s</strong></td></tr>`,
			d.IncidentEnd.Format(timeFormat), formatDowntime(d.IncidentStart, d.IncidentEnd),
		)
	}
	if d.LastStatusCode != nil {
		rows += fmt.Sprintf(`<tr><td style="padding:8px;color:#64748b;">Last HTTP Code</td><td style="padding:8px;">%d</td></tr>`, *d.LastStatusCode)
	}
	if d.LastResponseMs != nil {
		rows += fmt.Sprintf(`<tr><td style="padding:8px;color:#64748b;">Last Response</td><td style="padding:8px;">%d ms</td></tr>`, *d.LastResponseMs)
	}
	if d.Description != nil && *d.Description != "" {
		rows += fmt.Sprintf(`<tr><td style="padding:8px;color:#64748b;">Details</td><td style="padding:8px;">%s</td></tr>`, esc(*d.Description))
	} else if d.LastError != nil && *d.LastError != "" {
		rows += fmt.Sprintf(`<tr><td style="padding:8px;color:#64748b;">Last Error</td><td style="padding:8px;">%s</td></tr>`, esc(*d.LastError))
	}

	mlSection := ""
	if d.MLRiskLevel != nil && d.MLFailureProbability != nil {
		anomalies := 0
		if d.MLAnomalyCount != nil {
			anomalies = *d.MLAnomalyCount
		}
		trend := "—"
		if d.MLLatencyTrend != nil {
			trend = *d.MLLatencyTrend
		}
		mlSection = fmt.Sprintf(`
		<div style="margin-top:16px;padding:14px;background:#f8fafc;border:1px solid #e2e8f0;border-radius:10px;">
			<div style="font-size:12px;text-transform:uppercase;color:#64748b;font-weight:700;margin-bottom:6px;">ML Risk Snapshot</div>
			<div style="font-size:14px;color:#0f172a;">
				Risk: <strong>%s (%.0f%%)</strong> · Anomalies: <strong>%d</strong> · Trend: <strong>%s</strong>
			</div>
		</div>`, esc(*d.MLRiskLevel), *d.MLFailureProbability*100, anomalies, esc(trend))
	}

	return fmt.Sprintf(`<!DOCTYPE html>
<html><body style="margin:0;padding:20px;background:#f1f5f9;font-family:'Segoe UI',Arial,sans-serif;color:#0f172a;">
  <div style="max-width:600px;margin:0 auto;background:#ffffff;border-radius:14px;overflow:hidden;border:1px solid #e2e8f0;">
    <div style="background:%s;color:#ffffff;padding:18px 24px;">
      <div style="font-size:11px;letter-spacing:0.08em;font-weight:700;opacity:0.9;">%s</div>
      <h2 style="margin:4px 0 0;font-size:20px;">%s</h2>
    </div>
    <div style="padding:22px 24px;">
      <p style="margin:0 0 14px;">Hello %s,</p>
      <table style="width:100%%;border-collapse:collapse;font-size:14px;">%s</table>
      %s
      <div style="margin-top:20px;">
        <a href="%s/incidents" style="display:inline-block;background:#2563eb;color:#ffffff;text-decoration:none;padding:10px 18px;border-radius:8px;font-weight:600;font-size:14px;">Open Incidents Dashboard</a>
      </div>
      <p style="margin:22px 0 0;font-size:12px;color:#64748b;">Sent automatically by ServiceWatch Monitoring Platform.</p>
    </div>
  </div>
</body></html>`, accent, badgeText, heading, esc(d.UserName), rows, mlSection, esc(frontendURL))
}
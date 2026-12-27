package notifications

import (
	"context"
	"fmt"
	"log"
	"time"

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
func (p *Processor) send(ctx context.Context, n models.Notification) {
	data, err := p.repo.GetNotificationEmailData(ctx, n.ID)
	if err != nil {
		// Nothing to send (e.g. the incident was deleted). Give up.
		_ = p.repo.MarkNotificationFailed(ctx, n.ID, err.Error())
		return
	}

	subject, body := BuildEmail(*data, p.frontendURL)

	if err := p.mailer.Send(data.UserEmail, subject, body); err != nil {
		p.handleFailure(ctx, n, err)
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

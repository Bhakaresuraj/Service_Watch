package notifications

import (
	"context"
	"log"
	"time"

	"github.com/Bhakaresuraj/Service_Watch/Server/internal/repositories"
)

type ReportScheduler struct {
	repo        *repositories.ReportRepository
	mailer      Mailer
	pollEvery   time.Duration
	frontendURL string
}

func NewReportScheduler(
	repo *repositories.ReportRepository,
	mailer Mailer,
	pollMinutes int,
	frontendURL string,
) *ReportScheduler {
	if pollMinutes <= 0 {
		pollMinutes = 15
	}
	return &ReportScheduler{
		repo:        repo,
		mailer:      mailer,
		pollEvery:   time.Duration(pollMinutes) * time.Minute,
		frontendURL: frontendURL,
	}
}

func (s *ReportScheduler) Run(ctx context.Context) {
	log.Printf("report scheduler started (checking every %s)", s.pollEvery)
	ticker := time.NewTicker(s.pollEvery)
	defer ticker.Stop()

	for {
		s.processDue(ctx)
		select {
		case <-ctx.Done():
			log.Println("report scheduler stopped")
			return
		case <-ticker.C:
		}
	}
}

func (s *ReportScheduler) processDue(ctx context.Context) {
	recipients, err := s.repo.GetDueRecipients(ctx)
	if err != nil {
		if ctx.Err() == nil {
			log.Printf("report scheduler: %v", err)
		}
		return
	}

	for _, rec := range recipients {
		if ctx.Err() != nil {
			return
		}
		if err := s.send(ctx, rec.UserID, rec.UserName, rec.UserEmail, rec.ReportFrequency, true); err != nil {
			log.Printf("report (%s) for %s failed: %v", rec.ReportFrequency, rec.UserEmail, err)
		}
	}
}

// SendTestNow immediately emails a user's current status + ML digest (for demos/testing).
func (s *ReportScheduler) SendTestNow(ctx context.Context, userID string) (int, error) {
	name, email, err := s.repo.GetUserBasicInfo(ctx, userID)
	if err != nil {
		return 0, err
	}
	since := time.Now().Add(-24 * time.Hour)
	rows, err := s.repo.GetUserServiceStats(ctx, userID, since)
	if err != nil {
		return 0, err
	}
	if err := s.send(ctx, userID, name, email, "TEST", false); err != nil {
		return 0, err
	}
	return len(rows), nil
}

func (s *ReportScheduler) send(
	ctx context.Context,
	userID, userName, userEmail, period string,
	updateTimestamp bool,
) error {
	since := time.Now().Add(-7 * 24 * time.Hour)
	if period == "DAILY" || period == "TEST" {
		since = time.Now().Add(-24 * time.Hour)
	}

	rows, err := s.repo.GetUserServiceStats(ctx, userID, since)
	if err != nil {
		return err
	}

	subject, textBody, htmlBody := BuildReportEmail(userName, period, since, rows, s.frontendURL)

	var sendErr error
	if hm, ok := s.mailer.(HTMLMailer); ok {
		sendErr = hm.SendHTML(userEmail, subject, textBody, htmlBody)
	} else {
		sendErr = s.mailer.Send(userEmail, subject, textBody)
	}

	if sendErr != nil {
		msg := sendErr.Error()
		_ = s.repo.LogReport(ctx, userID, period, "FAILED", len(rows), &msg)
		return sendErr
	}

	_ = s.repo.LogReport(ctx, userID, period, "SENT", len(rows), nil)
	if updateTimestamp {
		_ = s.repo.MarkReportSent(ctx, userID)
	}
	log.Printf("report (%s) sent to %s (%d services)", period, userEmail, len(rows))
	return nil
}
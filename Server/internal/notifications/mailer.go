package notifications

import (
	"log"
	"net/smtp"
	"strings"
)

// Mailer sends one email. Having an interface lets us swap the real SMTP
// sender for a simple "print to console" sender during development.
type Mailer interface {
	Send(to, subject, body string) error
}

// ---------------------------------------------------------------------
// SMTPMailer sends real emails (Gmail, Outlook, Mailtrap, AWS SES, ...).
// ---------------------------------------------------------------------

type SMTPMailer struct {
	host, port, username, password, from string
}

func NewSMTPMailer(host, port, username, password, from string) *SMTPMailer {
	return &SMTPMailer{host: host, port: port, username: username, password: password, from: from}
}

func (m *SMTPMailer) Send(to, subject, body string) error {
	// Header values must not contain line breaks (header injection).
	subject = strings.NewReplacer("\r", " ", "\n", " ").Replace(subject)

	message := strings.Join([]string{
		"From: " + m.from,
		"To: " + to,
		"Subject: " + subject,
		"MIME-Version: 1.0",
		"Content-Type: text/plain; charset=UTF-8",
		"",
		body,
	}, "\r\n")

	var auth smtp.Auth
	if m.username != "" {
		auth = smtp.PlainAuth("", m.username, m.password, m.host)
	}

	// The envelope sender must be a bare address, without the display name.
	envelopeFrom := m.from
	if start := strings.Index(envelopeFrom, "<"); start >= 0 {
		envelopeFrom = strings.TrimSuffix(envelopeFrom[start+1:], ">")
	}

	// smtp.SendMail upgrades the connection with STARTTLS when the server
	// supports it (port 587).
	return smtp.SendMail(m.host+":"+m.port, auth, envelopeFrom, []string{to}, []byte(message))
}

// ---------------------------------------------------------------------
// LogMailer just prints the email. Used when SMTP_HOST is not configured.
// ---------------------------------------------------------------------

type LogMailer struct{}

func (LogMailer) Send(to, subject, body string) error {
	log.Printf("[email not configured - printing instead]\nTo: %s\nSubject: %s\n\n%s\n", to, subject, body)
	return nil
}

// NewMailer picks the right mailer from the configuration.
func NewMailer(host, port, username, password, from string) Mailer {
	if host == "" {
		log.Println("SMTP_HOST is empty: emails will be printed to the console")
		return LogMailer{}
	}
	log.Printf("emails will be sent through SMTP server %s:%s", host, port)
	return NewSMTPMailer(host, port, username, password, from)
}

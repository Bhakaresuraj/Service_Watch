package notifications

import (
	"fmt"
	"log"
	"net/smtp"
	"strings"
)

type Mailer interface {
	Send(to, subject, body string) error
}

// HTMLMailer is an optional upgrade implemented by SMTPMailer and LogMailer.
type HTMLMailer interface {
	Mailer
	SendHTML(to, subject, textBody, htmlBody string) error
}

type SMTPMailer struct {
	host, port, username, password, from string
}

func NewSMTPMailer(host, port, username, password, from string) *SMTPMailer {
	return &SMTPMailer{host: host, port: port, username: username, password: password, from: from}
}

func (m *SMTPMailer) Send(to, subject, body string) error {
	return m.sendRaw(to, subject, "text/plain; charset=UTF-8", body)
}

func (m *SMTPMailer) SendHTML(to, subject, textBody, htmlBody string) error {
	boundary := "servicewatch-boundary-9a8b7c"
	body := strings.Join([]string{
		"--" + boundary,
		"Content-Type: text/plain; charset=UTF-8",
		"",
		textBody,
		"--" + boundary,
		"Content-Type: text/html; charset=UTF-8",
		"",
		htmlBody,
		"--" + boundary + "--",
		"",
	}, "\r\n")

	contentType := fmt.Sprintf("multipart/alternative; boundary=\"%s\"", boundary)
	return m.sendRaw(to, subject, contentType, body)
}

func (m *SMTPMailer) sendRaw(to, subject, contentType, body string) error {
	// Prevent header injection.
	clean := strings.NewReplacer("\r", " ", "\n", " ")
	subject = clean.Replace(subject)
	to = clean.Replace(to)

	message := strings.Join([]string{
		"From: " + m.from,
		"To: " + to,
		"Subject: " + subject,
		"MIME-Version: 1.0",
		"Content-Type: " + contentType,
		"",
		body,
	}, "\r\n")

	var auth smtp.Auth
	if m.username != "" {
		auth = smtp.PlainAuth("", m.username, m.password, m.host)
	}

	envelopeFrom := m.from
	if start := strings.Index(envelopeFrom, "<"); start >= 0 {
		envelopeFrom = strings.TrimSuffix(envelopeFrom[start+1:], ">")
	}

	return smtp.SendMail(m.host+":"+m.port, auth, envelopeFrom, []string{to}, []byte(message))
}

type LogMailer struct{}

func (LogMailer) Send(to, subject, body string) error {
	log.Printf("[email not configured - printing instead]\nTo: %s\nSubject: %s\n\n%s\n", to, subject, body)
	return nil
}

func (l LogMailer) SendHTML(to, subject, textBody, _ string) error {
	return l.Send(to, subject, textBody)
}

func NewMailer(host, port, username, password, from string) Mailer {
	if host == "" {
		log.Println("SMTP_HOST is empty: emails will be printed to the console")
		return LogMailer{}
	}
	log.Printf("emails will be sent through SMTP server %s:%s", host, port)
	return NewSMTPMailer(host, port, username, password, from)
}
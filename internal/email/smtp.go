package email

import (
	"context"
	"crypto/tls"
	"fmt"
	"net/smtp"
	"strings"
	"time"

	"github.com/floreaGabriel/ggdevs-email-service/internal/config"
)

// Service handles email operations
type Service struct {
	config *config.Config
}

// NewService creates a new email service
func NewService(cfg *config.Config) *Service {
	return &Service{
		config: cfg,
	}
}

// Send sends an email using SMTP
func (s *Service) Send(ctx context.Context, req *SendRequest) error {
	// Validate request
	if err := req.Validate(); err != nil {
		return fmt.Errorf("validation failed: %w", err)
	}

	// Build email message
	message := s.buildMessage(req)

	// Prepare recipients list
	recipients := append([]string{}, req.To...)
	recipients = append(recipients, req.CC...)
	recipients = append(recipients, req.BCC...)

	// Send via SMTP
	if err := s.sendSMTP(message, recipients); err != nil {
		return fmt.Errorf("%w: %v", ErrSendFailed, err)
	}

	return nil
}

// buildMessage constructs the email message with headers
func (s *Service) buildMessage(req *SendRequest) string {
	var builder strings.Builder

	// From header
	builder.WriteString(fmt.Sprintf("From: %s\r\n", s.config.SMTPFrom))

	// To header
	builder.WriteString(fmt.Sprintf("To: %s\r\n", strings.Join(req.To, ", ")))

	// CC header (if present)
	if len(req.CC) > 0 {
		builder.WriteString(fmt.Sprintf("Cc: %s\r\n", strings.Join(req.CC, ", ")))
	}

	// Subject header
	builder.WriteString(fmt.Sprintf("Subject: %s\r\n", req.Subject))

	// Additional headers
	builder.WriteString("MIME-Version: 1.0\r\n")
	builder.WriteString("Content-Type: text/plain; charset=\"utf-8\"\r\n")
	builder.WriteString(fmt.Sprintf("Date: %s\r\n", time.Now().Format(time.RFC1123Z)))

	// Empty line separating headers from body
	builder.WriteString("\r\n")

	// Body
	builder.WriteString(req.Body)

	return builder.String()
}

// sendSMTP sends the email using SMTP with TLS
func (s *Service) sendSMTP(message string, recipients []string) error {
	// Connect to SMTP server
	serverAddr := fmt.Sprintf("%s:%d", s.config.SMTPHost, s.config.SMTPPort)

	// Setup authentication
	auth := smtp.PlainAuth(
		"",
		s.config.SMTPUsername,
		s.config.SMTPPassword,
		s.config.SMTPHost,
	)

	// For port 587 (STARTTLS)
	if s.config.SMTPPort == 587 {
		return s.sendWithStartTLS(serverAddr, auth, message, recipients)
	}

	// For port 465 (SSL/TLS) or other ports
	return smtp.SendMail(
		serverAddr,
		auth,
		s.config.SMTPFrom,
		recipients,
		[]byte(message),
	)
}

// sendWithStartTLS sends email using STARTTLS (port 587)
func (s *Service) sendWithStartTLS(serverAddr string, auth smtp.Auth, message string, recipients []string) error {
	// Create TLS config
	tlsConfig := &tls.Config{
		ServerName: s.config.SMTPHost,
		MinVersion: tls.VersionTLS12,
	}

	// Connect to server
	client, err := smtp.Dial(serverAddr)
	if err != nil {
		return fmt.Errorf("dial failed: %w", err)
	}
	defer client.Close()

	// Start TLS
	if err = client.StartTLS(tlsConfig); err != nil {
		return fmt.Errorf("STARTTLS failed: %w", err)
	}

	// Authenticate
	if err = client.Auth(auth); err != nil {
		return fmt.Errorf("authentication failed: %w", err)
	}

	// Set sender
	if err = client.Mail(s.config.SMTPFrom); err != nil {
		return fmt.Errorf("MAIL FROM failed: %w", err)
	}

	// Set recipients
	for _, recipient := range recipients {
		if err = client.Rcpt(recipient); err != nil {
			return fmt.Errorf("RCPT TO failed for %s: %w", recipient, err)
		}
	}

	// Send data
	w, err := client.Data()
	if err != nil {
		return fmt.Errorf("DATA command failed: %w", err)
	}

	_, err = w.Write([]byte(message))
	if err != nil {
		return fmt.Errorf("writing message failed: %w", err)
	}

	err = w.Close()
	if err != nil {
		return fmt.Errorf("closing data writer failed: %w", err)
	}

	// Quit
	return client.Quit()
}

package monitor

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"net/smtp"
	"strconv"
	"time"

	"lp.ag-media.ru/internal/config"
)

// Notifier sends deploy and health event notifications via webhook and email.
type Notifier struct {
	webhookURL string
	smtp       config.SMTPConfig
	httpClient *http.Client
}

// NewNotifier creates a new Notifier from the notifications configuration.
func NewNotifier(cfg config.NotificationsConfig) *Notifier {
	return &Notifier{
		webhookURL: cfg.WebhookURL,
		smtp:       cfg.SMTP,
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

// webhookPayload is the JSON structure sent to the webhook URL.
type webhookPayload struct {
	Event     string `json:"event"`
	Project   string `json:"project"`
	Message   string `json:"message"`
	Timestamp string `json:"timestamp"`
}

// SendDeployNotification sends a deployment event notification.
func (n *Notifier) SendDeployNotification(ctx context.Context, projectName, status, message string) error {
	event := "deploy." + status

	payload := webhookPayload{
		Event:     event,
		Project:   projectName,
		Message:   message,
		Timestamp: time.Now().UTC().Format(time.RFC3339),
	}

	subject := fmt.Sprintf("[Deploy] %s — %s", projectName, status)
	body := fmt.Sprintf("Project: %s\nStatus: %s\nMessage: %s\nTime: %s",
		projectName, status, message, payload.Timestamp,
	)

	n.sendWebhook(ctx, payload)
	n.sendEmail(ctx, subject, body)

	return nil
}

// SendHealthNotification sends a health-related event notification.
func (n *Notifier) SendHealthNotification(ctx context.Context, projectName, event, message string) error {
	payload := webhookPayload{
		Event:     "health." + event,
		Project:   projectName,
		Message:   message,
		Timestamp: time.Now().UTC().Format(time.RFC3339),
	}

	subject := fmt.Sprintf("[Health] %s — %s", projectName, event)
	body := fmt.Sprintf("Project: %s\nEvent: %s\nMessage: %s\nTime: %s",
		projectName, event, message, payload.Timestamp,
	)

	n.sendWebhook(ctx, payload)
	n.sendEmail(ctx, subject, body)

	return nil
}

// sendWebhook posts a JSON payload to the configured webhook URL.
// It logs errors but does not return them (best-effort).
func (n *Notifier) sendWebhook(ctx context.Context, payload webhookPayload) {
	if n.webhookURL == "" {
		return
	}

	data, err := json.Marshal(payload)
	if err != nil {
		slog.Error("failed to marshal webhook payload", "error", err)
		return
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, n.webhookURL, bytes.NewReader(data))
	if err != nil {
		slog.Error("failed to create webhook request", "error", err)
		return
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := n.httpClient.Do(req)
	if err != nil {
		slog.Error("failed to send webhook", "url", n.webhookURL, "error", err)
		return
	}
	resp.Body.Close()

	if resp.StatusCode >= 400 {
		slog.Error("webhook returned error status",
			"url", n.webhookURL,
			"status", resp.StatusCode,
		)
	}
}

// sendEmail sends a notification email via SMTP with PLAIN auth.
// It logs errors but does not return them (best-effort).
func (n *Notifier) sendEmail(ctx context.Context, subject, body string) {
	if n.smtp.Host == "" || n.smtp.From == "" {
		return
	}

	addr := n.smtp.Host + ":" + strconv.Itoa(n.smtp.Port)

	var auth smtp.Auth
	if n.smtp.User != "" {
		auth = smtp.PlainAuth("", n.smtp.User, n.smtp.Password, n.smtp.Host)
	}

	msg := fmt.Sprintf("From: %s\r\nTo: %s\r\nSubject: %s\r\n\r\n%s",
		n.smtp.From, n.smtp.From, subject, body,
	)

	err := smtp.SendMail(addr, auth, n.smtp.From, []string{n.smtp.From}, []byte(msg))
	if err != nil {
		slog.Error("failed to send email notification",
			"smtp_host", addr,
			"error", err,
		)
	}
}

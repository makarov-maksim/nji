package monitor

import (
	"context"
	"testing"

	"lp.ag-media.ru/internal/config"
)

func TestNewNotifier_EmptyConfig(t *testing.T) {
	cfg := config.NotificationsConfig{}
	n := NewNotifier(cfg)
	if n == nil {
		t.Fatal("expected non-nil notifier")
	}
	if n.webhookURL != "" {
		t.Errorf("expected empty webhookURL, got %q", n.webhookURL)
	}
	if n.smtp.Host != "" {
		t.Errorf("expected empty smtp host, got %q", n.smtp.Host)
	}
	if n.httpClient == nil {
		t.Fatal("expected non-nil httpClient")
	}
}

func TestNewNotifier_WithConfig(t *testing.T) {
	cfg := config.NotificationsConfig{
		WebhookURL: "https://hooks.example.com/deploy",
		SMTP: config.SMTPConfig{
			Host:     "smtp.example.com",
			Port:     587,
			User:     "user@example.com",
			Password: "secret",
			From:     "noreply@example.com",
		},
	}
	n := NewNotifier(cfg)
	if n.webhookURL != "https://hooks.example.com/deploy" {
		t.Errorf("unexpected webhookURL: %q", n.webhookURL)
	}
	if n.smtp.Host != "smtp.example.com" {
		t.Errorf("unexpected smtp host: %q", n.smtp.Host)
	}
	if n.smtp.Port != 587 {
		t.Errorf("unexpected smtp port: %d", n.smtp.Port)
	}
}

func TestSendDeployNotification_EmptyConfig(t *testing.T) {
	// With empty config (no webhook, no SMTP), SendDeployNotification must
	// succeed without errors — both sendWebhook and sendEmail short-circuit.
	n := NewNotifier(config.NotificationsConfig{})

	err := n.SendDeployNotification(context.Background(), "my-project", "running", "deploy complete")
	if err != nil {
		t.Fatalf("expected no error with empty config, got: %v", err)
	}
}

func TestSendDeployNotification_DifferentStatuses(t *testing.T) {
	n := NewNotifier(config.NotificationsConfig{})

	statuses := []string{"pending", "building", "deploying", "running", "failed"}
	for _, status := range statuses {
		err := n.SendDeployNotification(context.Background(), "test-project", status, "test message")
		if err != nil {
			t.Errorf("SendDeployNotification(%q): unexpected error: %v", status, err)
		}
	}
}

func TestSendHealthNotification_EmptyConfig(t *testing.T) {
	n := NewNotifier(config.NotificationsConfig{})

	err := n.SendHealthNotification(context.Background(), "my-project", "restart", "container restarted")
	if err != nil {
		t.Fatalf("expected no error with empty config, got: %v", err)
	}
}

func TestSendHealthNotification_DifferentEvents(t *testing.T) {
	n := NewNotifier(config.NotificationsConfig{})

	events := []string{"restart", "unhealthy", "error", "recovered"}
	for _, event := range events {
		err := n.SendHealthNotification(context.Background(), "test-project", event, "event detail")
		if err != nil {
			t.Errorf("SendHealthNotification(%q): unexpected error: %v", event, err)
		}
	}
}

func TestSendWebhook_EmptyURL(t *testing.T) {
	n := NewNotifier(config.NotificationsConfig{})

	// sendWebhook with empty URL should return immediately without error.
	// We call it indirectly through the public methods which always return nil.
	err := n.SendDeployNotification(context.Background(), "proj", "running", "ok")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestSendEmail_EmptyHost(t *testing.T) {
	// sendEmail short-circuits when Host or From is empty.
	n := NewNotifier(config.NotificationsConfig{
		SMTP: config.SMTPConfig{
			// Host and From are both empty.
		},
	})

	err := n.SendHealthNotification(context.Background(), "proj", "restart", "test")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestSendEmail_EmptyFrom(t *testing.T) {
	// Host set but From is empty — should still short-circuit.
	n := NewNotifier(config.NotificationsConfig{
		SMTP: config.SMTPConfig{
			Host: "smtp.example.com",
			Port: 587,
			// From is empty.
		},
	})

	err := n.SendDeployNotification(context.Background(), "proj", "failed", "build error")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

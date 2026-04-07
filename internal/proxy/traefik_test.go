package proxy

import (
	"fmt"
	"strings"
	"testing"

	"lp.ag-media.ru/internal/domain"
)

func TestContainerLabels_SingleDomain(t *testing.T) {
	domains := []domain.Domain{
		{Domain: "example.com"},
	}
	labels := ContainerLabels("myapp", domains, 3000)

	// traefik.enable must be true
	if labels["traefik.enable"] != "true" {
		t.Errorf("traefik.enable = %q, want %q", labels["traefik.enable"], "true")
	}

	// Router rule should contain exactly one Host
	ruleKey := "traefik.http.routers.myapp.rule"
	expectedRule := "Host(`example.com`)"
	if labels[ruleKey] != expectedRule {
		t.Errorf("rule = %q, want %q", labels[ruleKey], expectedRule)
	}

	// TLS enabled
	if labels["traefik.http.routers.myapp.tls"] != "true" {
		t.Error("tls must be true")
	}

	// Cert resolver
	if labels["traefik.http.routers.myapp.tls.certresolver"] != "letsencrypt" {
		t.Error("certresolver must be letsencrypt")
	}

	// Port
	portKey := "traefik.http.services.myapp.loadbalancer.server.port"
	if labels[portKey] != "3000" {
		t.Errorf("port = %q, want %q", labels[portKey], "3000")
	}
}

func TestContainerLabels_MultipleDomains(t *testing.T) {
	domains := []domain.Domain{
		{Domain: "example.com"},
		{Domain: "www.example.com"},
		{Domain: "api.example.com"},
	}
	labels := ContainerLabels("myapp", domains, 8080)

	ruleKey := "traefik.http.routers.myapp.rule"
	rule := labels[ruleKey]

	// Should contain OR-ed hosts
	expectedRule := "Host(`example.com`) || Host(`www.example.com`) || Host(`api.example.com`)"
	if rule != expectedRule {
		t.Errorf("rule = %q, want %q", rule, expectedRule)
	}

	// Should contain all three Host entries
	for _, d := range domains {
		hostPart := fmt.Sprintf("Host(`%s`)", d.Domain)
		if !strings.Contains(rule, hostPart) {
			t.Errorf("rule missing host %q", d.Domain)
		}
	}

	// Verify OR separator count
	parts := strings.Split(rule, " || ")
	if len(parts) != 3 {
		t.Errorf("expected 3 OR-separated parts, got %d", len(parts))
	}
}

func TestContainerLabels_CorrectPort(t *testing.T) {
	tests := []struct {
		port     int
		expected string
	}{
		{3000, "3000"},
		{8080, "8080"},
		{443, "443"},
		{9999, "9999"},
	}

	for _, tt := range tests {
		t.Run(fmt.Sprintf("port_%d", tt.port), func(t *testing.T) {
			domains := []domain.Domain{{Domain: "test.com"}}
			labels := ContainerLabels("proj", domains, tt.port)
			portKey := "traefik.http.services.proj.loadbalancer.server.port"
			if labels[portKey] != tt.expected {
				t.Errorf("port = %q, want %q", labels[portKey], tt.expected)
			}
		})
	}
}

func TestEmptyLabels(t *testing.T) {
	labels := EmptyLabels("myapp")

	if labels["traefik.enable"] != "false" {
		t.Errorf("traefik.enable = %q, want %q", labels["traefik.enable"], "false")
	}

	if len(labels) != 1 {
		t.Errorf("expected exactly 1 label, got %d", len(labels))
	}
}

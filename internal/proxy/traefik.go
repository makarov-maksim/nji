package proxy

import (
	"fmt"
	"strings"

	"lp.ag-media.ru/internal/domain"
)

// ContainerLabels generates Docker labels for Traefik routing.
// For multiple domains it builds an OR-ed Host rule: Host(`d1`) || Host(`d2`).
func ContainerLabels(projectName string, domains []domain.Domain, port int) map[string]string {
	labels := map[string]string{
		"traefik.enable": "true",
	}

	routerPrefix := fmt.Sprintf("traefik.http.routers.%s", projectName)
	servicePrefix := fmt.Sprintf("traefik.http.services.%s", projectName)

	// Build Host rule.
	var hostParts []string
	for _, d := range domains {
		hostParts = append(hostParts, fmt.Sprintf("Host(`%s`)", d.Domain))
	}
	labels[routerPrefix+".rule"] = strings.Join(hostParts, " || ")

	labels[routerPrefix+".tls"] = "true"
	labels[routerPrefix+".tls.certresolver"] = "letsencrypt"

	labels[servicePrefix+".loadbalancer.server.port"] = fmt.Sprintf("%d", port)

	return labels
}

// EmptyLabels returns labels with traefik.enable=false for draining traffic.
func EmptyLabels(projectName string) map[string]string {
	_ = projectName // kept for API symmetry
	return map[string]string{
		"traefik.enable": "false",
	}
}

package api

import (
	"fmt"
	"net/http"

	"github.com/go-chi/chi/v5"
	chiMiddleware "github.com/go-chi/chi/v5/middleware"

	"lp.ag-media.ru/internal/api/handlers"
	"lp.ag-media.ru/internal/api/middleware"
	"lp.ag-media.ru/internal/service"
)

// RouterDeps groups the dependencies needed to build the full HTTP router.
type RouterDeps struct {
	AuthService *service.AuthService
	AuthHandler *handlers.AuthHandler
	ProjectHandler         *handlers.ProjectHandler
	DeploymentHandler      *handlers.DeploymentHandler
	EnvVarHandler          *handlers.EnvVarHandler
	DomainHandler          *handlers.DomainHandler
	MonitoringHandler      *handlers.MonitoringHandler
	WebhookHandler         *handlers.WebhookHandler
	PublicLeadHandler      *handlers.PublicLeadHandler
	LeadHandler            *handlers.LeadHandler
	PublicAnalyticsHandler *handlers.PublicAnalyticsHandler
	AnalyticsHandler       *handlers.AnalyticsHandler
}

// NewRouter creates and configures the HTTP router with all middleware and routes.
func NewRouter(deps *RouterDeps) chi.Router {
	r := chi.NewRouter()

	// Global middleware
	r.Use(chiMiddleware.RequestID)
	r.Use(chiMiddleware.RealIP)
	r.Use(middleware.Logger)
	r.Use(chiMiddleware.Recoverer)

	// Rate limiting: 20 requests/sec per IP, burst of 40
	r.Use(middleware.NewRateLimiter(20, 40))

	// System health check (no auth)
	r.Get("/api/v1/system/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"ok"}`))
	})

	// Auth routes (no auth middleware)
	r.Post("/api/v1/auth/login", deps.AuthHandler.Login)
	r.Post("/api/v1/auth/logout", deps.AuthHandler.Logout)

	// Webhook routes (no auth, own verification)
	r.Mount("/api/webhooks", deps.WebhookHandler.Routes())

	// Public routes (no auth, CORS)
	r.Route("/api/v1/public", func(r chi.Router) {
		r.Use(middleware.CORS)

		// Leads: 5 rps
		r.Route("/leads", func(r chi.Router) {
			r.Use(middleware.NewRateLimiter(5, 10))
			r.Post("/", deps.PublicLeadHandler.Submit)
			r.Options("/", deps.PublicLeadHandler.Submit)
		})

		// Analytics: 30 rps
		r.Route("/analytics", func(r chi.Router) {
			r.Use(middleware.NewRateLimiter(30, 60))
			r.Post("/events", deps.PublicAnalyticsHandler.IngestEvents)
			r.Options("/events", deps.PublicAnalyticsHandler.IngestEvents)
			r.Post("/session", deps.PublicAnalyticsHandler.SessionSignal)
			r.Options("/session", deps.PublicAnalyticsHandler.SessionSignal)
		})
	})

	// Authenticated routes
	authMw := middleware.RequireAuth(deps.AuthService)

	r.Group(func(r chi.Router) {
		r.Use(authMw)

		// Auth: current user
		r.Get("/api/v1/auth/me", deps.AuthHandler.Me)

		// API keys
		r.Get("/api/v1/api-keys", deps.AuthHandler.ListAPIKeys)
		r.Post("/api/v1/api-keys", deps.AuthHandler.CreateAPIKey)
		r.Delete("/api/v1/api-keys/{id}", deps.AuthHandler.RevokeAPIKey)

		// User management
		r.Get("/api/v1/users", deps.AuthHandler.ListUsers)
		r.Post("/api/v1/users", deps.AuthHandler.CreateUser)
		r.Put("/api/v1/users/{userID}/password", deps.AuthHandler.ChangePassword)
		r.Delete("/api/v1/users/{userID}", deps.AuthHandler.DeleteUser)

		// Projects: list + create
		r.Get("/api/v1/projects", deps.ProjectHandler.List)
		r.Post("/api/v1/projects", deps.ProjectHandler.Create)

		// Per-project routes (all under {projectID})
		r.Route("/api/v1/projects/{projectID}", func(r chi.Router) {
			// Project CRUD
			r.Get("/", deps.ProjectHandler.Get)
			r.Patch("/", deps.ProjectHandler.Update)
			r.Delete("/", deps.ProjectHandler.Delete)

			// Deployments
			r.Mount("/", deps.DeploymentHandler.Routes())

			// Domains
			r.Mount("/domains", deps.DomainHandler.Routes())

			// Environment variables
			deps.EnvVarHandler.Routes(r)

			// Monitoring
			deps.MonitoringHandler.Routes(r)

			// Leads
			r.Mount("/leads", deps.LeadHandler.Routes())

			// Analytics
			r.Mount("/analytics", deps.AnalyticsHandler.Routes())
		})
	})

	// go-import vanity URL: go install lp.ag-media.ru/cmd/cli@latest
	r.Get("/*", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("go-get") == "1" {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			fmt.Fprintf(w, `<!DOCTYPE html><html><head><meta name="go-import" content="lp.ag-media.ru git https://github.com/makarov-maksim/nji"></head></html>`)
			return
		}
		SPAHandler().ServeHTTP(w, r)
	})

	// SPA handler: fallback for all non-API routes
	r.NotFound(SPAHandler().ServeHTTP)

	return r
}

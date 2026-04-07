package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Server        ServerConfig        `yaml:"server"`
	Database      DatabaseConfig      `yaml:"database"`
	Encryption    EncryptionConfig    `yaml:"encryption"`
	Auth          AuthConfig          `yaml:"auth"`
	Docker        DockerConfig        `yaml:"docker"`
	Traefik       TraefikConfig       `yaml:"traefik"`
	Monitoring    MonitoringConfig    `yaml:"monitoring"`
	Notifications NotificationsConfig `yaml:"notifications"`
	Deploy        DeployConfig        `yaml:"deploy"`
	Analytics     AnalyticsConfig     `yaml:"analytics"`
}

type ServerConfig struct {
	Host            string `yaml:"host"`
	Port            int    `yaml:"port"`
	BaseURL         string `yaml:"base_url"`
	TechnicalDomain string `yaml:"technical_domain"` // e.g. "lp.ag-media.ru" → projects get <slug>.lp.ag-media.ru
}

type DatabaseConfig struct {
	Host           string `yaml:"host"`
	Port           int    `yaml:"port"`
	Name           string `yaml:"name"`
	User           string `yaml:"user"`
	Password       string `yaml:"password"`
	MaxConnections int    `yaml:"max_connections"`
}

func (d DatabaseConfig) DSN() string {
	return fmt.Sprintf("postgres://%s:%s@%s:%d/%s?sslmode=disable",
		d.User, d.Password, d.Host, d.Port, d.Name)
}

type EncryptionConfig struct {
	KeyFile string `yaml:"key_file"`
}

type AuthConfig struct {
	SessionTTL time.Duration `yaml:"session_ttl"`
	BcryptCost int           `yaml:"bcrypt_cost"`
}

type DockerConfig struct {
	Network      string        `yaml:"network"`
	BuildTimeout time.Duration `yaml:"build_timeout"`
}

type TraefikConfig struct {
	ACMEEmail string `yaml:"acme_email"`
	Network   string `yaml:"network"`
}

type MonitoringConfig struct {
	HealthCheckInterval time.Duration `yaml:"health_check_interval"`
	MetricsInterval     time.Duration `yaml:"metrics_interval"`
	MaxRestarts         int           `yaml:"max_restarts"`
	RestartWindow       time.Duration `yaml:"restart_window"`
}

type NotificationsConfig struct {
	WebhookURL string     `yaml:"webhook_url"`
	SMTP       SMTPConfig `yaml:"smtp"`
}

type SMTPConfig struct {
	Host     string `yaml:"host"`
	Port     int    `yaml:"port"`
	User     string `yaml:"user"`
	Password string `yaml:"password"`
	From     string `yaml:"from"`
}

type DeployConfig struct {
	MaxImageHistory    int           `yaml:"max_image_history"`
	MaxBuildLogs       int           `yaml:"max_build_logs"`
	HealthCheckTimeout time.Duration `yaml:"health_check_timeout"`
	DrainTimeout       time.Duration `yaml:"drain_timeout"`
}

type AnalyticsConfig struct {
	BufferFlushInterval time.Duration `yaml:"buffer_flush_interval"` // default 2s
	BufferMaxBatch      int           `yaml:"buffer_max_batch"`      // default 500
	RetentionDays       int           `yaml:"retention_days"`        // default 90
}

// Defaults возвращает конфигурацию со значениями по умолчанию.
func Defaults() Config {
	return Config{
		Server: ServerConfig{
			Host: "0.0.0.0",
			Port: 8080,
		},
		Database: DatabaseConfig{
			Host:           "localhost",
			Port:           5432,
			Name:           "nji",
			User:           "nji",
			MaxConnections: 20,
		},
		Encryption: EncryptionConfig{
			KeyFile: "/etc/nji/encryption.key",
		},
		Auth: AuthConfig{
			SessionTTL: 24 * time.Hour,
			BcryptCost: 12,
		},
		Docker: DockerConfig{
			Network:      "nji_proxy",
			BuildTimeout: 10 * time.Minute,
		},
		Traefik: TraefikConfig{
			Network: "nji_proxy",
		},
		Monitoring: MonitoringConfig{
			HealthCheckInterval: 30 * time.Second,
			MetricsInterval:     10 * time.Second,
			MaxRestarts:         5,
			RestartWindow:       10 * time.Minute,
		},
		Deploy: DeployConfig{
			MaxImageHistory:    3,
			MaxBuildLogs:       20,
			HealthCheckTimeout: 60 * time.Second,
			DrainTimeout:       10 * time.Second,
		},
		Analytics: AnalyticsConfig{
			BufferFlushInterval: 2 * time.Second,
			BufferMaxBatch:      500,
			RetentionDays:       90,
		},
	}
}

// Load загружает конфигурацию из файла и переопределяет через env vars с префиксом NJI_.
func Load(path string) (Config, error) {
	cfg := Defaults()

	if path != "" {
		data, err := os.ReadFile(path)
		if err != nil {
			if !os.IsNotExist(err) {
				return cfg, fmt.Errorf("reading config: %w", err)
			}
			// Файл не найден — используем defaults + env vars
		} else {
			if err := yaml.Unmarshal(data, &cfg); err != nil {
				return cfg, fmt.Errorf("parsing config: %w", err)
			}
		}
	}

	applyEnv(&cfg)
	return cfg, nil
}

// applyEnv переопределяет значения конфигурации из переменных окружения с префиксом NJI_.
func applyEnv(cfg *Config) {
	if v := os.Getenv("NJI_SERVER_HOST"); v != "" {
		cfg.Server.Host = v
	}
	if v := os.Getenv("NJI_SERVER_PORT"); v != "" {
		if p, err := strconv.Atoi(v); err == nil {
			cfg.Server.Port = p
		}
	}
	if v := os.Getenv("NJI_SERVER_BASE_URL"); v != "" {
		cfg.Server.BaseURL = v
	}
	if v := os.Getenv("NJI_SERVER_TECHNICAL_DOMAIN"); v != "" {
		cfg.Server.TechnicalDomain = v
	}

	if v := os.Getenv("NJI_DATABASE_HOST"); v != "" {
		cfg.Database.Host = v
	}
	if v := os.Getenv("NJI_DATABASE_PORT"); v != "" {
		if p, err := strconv.Atoi(v); err == nil {
			cfg.Database.Port = p
		}
	}
	if v := os.Getenv("NJI_DATABASE_NAME"); v != "" {
		cfg.Database.Name = v
	}
	if v := os.Getenv("NJI_DATABASE_USER"); v != "" {
		cfg.Database.User = v
	}
	if v := os.Getenv("NJI_DATABASE_PASSWORD"); v != "" {
		cfg.Database.Password = v
	}
	if v := os.Getenv("NJI_DATABASE_MAX_CONNECTIONS"); v != "" {
		if p, err := strconv.Atoi(v); err == nil {
			cfg.Database.MaxConnections = p
		}
	}

	if v := os.Getenv("NJI_ENCRYPTION_KEY_FILE"); v != "" {
		cfg.Encryption.KeyFile = v
	}

	if v := os.Getenv("NJI_AUTH_SESSION_TTL"); v != "" {
		if d, err := time.ParseDuration(v); err == nil {
			cfg.Auth.SessionTTL = d
		}
	}
	if v := os.Getenv("NJI_AUTH_BCRYPT_COST"); v != "" {
		if p, err := strconv.Atoi(v); err == nil {
			cfg.Auth.BcryptCost = p
		}
	}

	if v := os.Getenv("NJI_DOCKER_NETWORK"); v != "" {
		cfg.Docker.Network = v
	}
	if v := os.Getenv("NJI_DOCKER_BUILD_TIMEOUT"); v != "" {
		if d, err := time.ParseDuration(v); err == nil {
			cfg.Docker.BuildTimeout = d
		}
	}

	if v := os.Getenv("NJI_TRAEFIK_ACME_EMAIL"); v != "" {
		cfg.Traefik.ACMEEmail = v
	}
	if v := os.Getenv("NJI_TRAEFIK_NETWORK"); v != "" {
		cfg.Traefik.Network = v
	}

	if v := os.Getenv("NJI_MONITORING_HEALTH_CHECK_INTERVAL"); v != "" {
		if d, err := time.ParseDuration(v); err == nil {
			cfg.Monitoring.HealthCheckInterval = d
		}
	}
	if v := os.Getenv("NJI_MONITORING_METRICS_INTERVAL"); v != "" {
		if d, err := time.ParseDuration(v); err == nil {
			cfg.Monitoring.MetricsInterval = d
		}
	}
	if v := os.Getenv("NJI_MONITORING_MAX_RESTARTS"); v != "" {
		if p, err := strconv.Atoi(v); err == nil {
			cfg.Monitoring.MaxRestarts = p
		}
	}

	if v := os.Getenv("NJI_NOTIFICATIONS_WEBHOOK_URL"); v != "" {
		cfg.Notifications.WebhookURL = v
	}
	if v := os.Getenv("NJI_NOTIFICATIONS_SMTP_HOST"); v != "" {
		cfg.Notifications.SMTP.Host = v
	}
	if v := os.Getenv("NJI_NOTIFICATIONS_SMTP_PORT"); v != "" {
		if p, err := strconv.Atoi(v); err == nil {
			cfg.Notifications.SMTP.Port = p
		}
	}

	if v := os.Getenv("NJI_DEPLOY_MAX_IMAGE_HISTORY"); v != "" {
		if p, err := strconv.Atoi(v); err == nil {
			cfg.Deploy.MaxImageHistory = p
		}
	}
	if v := os.Getenv("NJI_DEPLOY_MAX_BUILD_LOGS"); v != "" {
		if p, err := strconv.Atoi(v); err == nil {
			cfg.Deploy.MaxBuildLogs = p
		}
	}
	if v := os.Getenv("NJI_DEPLOY_HEALTH_CHECK_TIMEOUT"); v != "" {
		if d, err := time.ParseDuration(v); err == nil {
			cfg.Deploy.HealthCheckTimeout = d
		}
	}
	if v := os.Getenv("NJI_DEPLOY_DRAIN_TIMEOUT"); v != "" {
		if d, err := time.ParseDuration(v); err == nil {
			cfg.Deploy.DrainTimeout = d
		}
	}

	if v := os.Getenv("NJI_ANALYTICS_BUFFER_FLUSH_INTERVAL"); v != "" {
		if d, err := time.ParseDuration(v); err == nil {
			cfg.Analytics.BufferFlushInterval = d
		}
	}
	if v := os.Getenv("NJI_ANALYTICS_BUFFER_MAX_BATCH"); v != "" {
		if p, err := strconv.Atoi(v); err == nil {
			cfg.Analytics.BufferMaxBatch = p
		}
	}
	if v := os.Getenv("NJI_ANALYTICS_RETENTION_DAYS"); v != "" {
		if p, err := strconv.Atoi(v); err == nil {
			cfg.Analytics.RetentionDays = p
		}
	}
}

// Addr возвращает адрес для прослушивания (host:port).
func (s ServerConfig) Addr() string {
	return s.Host + ":" + strconv.Itoa(s.Port)
}

// ConfigPath ищет конфигурационный файл в стандартных путях.
func ConfigPath() string {
	paths := []string{
		"config.yml",
		"/etc/nji/config.yml",
	}
	for _, p := range paths {
		if _, err := os.Stat(p); err == nil {
			return p
		}
	}
	return ""
}

// Validate проверяет конфигурацию.
func (c Config) Validate() error {
	var errs []string
	if c.Server.Port < 1 || c.Server.Port > 65535 {
		errs = append(errs, "server.port must be 1-65535")
	}
	if c.Database.Host == "" {
		errs = append(errs, "database.host is required")
	}
	if c.Database.Password == "" {
		errs = append(errs, "database.password is required")
	}
	if c.Auth.BcryptCost < 4 || c.Auth.BcryptCost > 31 {
		errs = append(errs, "auth.bcrypt_cost must be 4-31")
	}
	if len(errs) > 0 {
		return fmt.Errorf("config validation: %s", strings.Join(errs, "; "))
	}
	return nil
}

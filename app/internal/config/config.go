// Package config loads noticoel's configuration.
//
// Infrastructure configuration (server, database, which notifiers are
// enabled, and their credentials) is deployment-specific, so it is read
// entirely from NOTICOEL_* environment variables, following the
// Twelve-Factor App convention — a Docker deployment needs nothing more
// than a docker-compose.yml with an `environment:` block, no config file
// to mount.
//
// The YAML file passed to Load is optional. It exists for structured
// business configuration that doesn't map cleanly onto environment
// variables: today, the Discord routing rules. If it's absent, Load
// simply falls back to environment variables and defaults. If an older-style file (with `server:`,
// `database:`, `notifiers:` sections) is still present, those values are
// used as a fallback wherever the corresponding environment variable
// isn't set, so upgrading doesn't break an existing deployment.
package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"

	"gopkg.in/yaml.v3"
)

// Config is the strongly typed application configuration.
type Config struct {
	Debug bool

	// Instance names this Noticoel server in notifications, e.g. "local".
	// Optional.
	Instance string

	Server    ServerConfig
	Auth      AuthConfig
	Database  DatabaseConfig
	Notifiers NotifiersConfig
}

// ServerConfig configures the HTTP server.
type ServerConfig struct {
	Host string
	Port int
}

// Addr returns the host:port pair the HTTP server should listen on.
func (s ServerConfig) Addr() string {
	return fmt.Sprintf("%s:%d", s.Host, s.Port)
}

// AuthConfig configures the API's bearer token authentication.
type AuthConfig struct {
	// Token authenticates incoming requests. There is no default: Load
	// fails if NOTICOEL_AUTH_TOKEN isn't set.
	Token string
}

// DatabaseConfig configures the SQLite database.
type DatabaseConfig struct {
	Path string
}

// NotifiersConfig configures the notification channels events are
// dispatched to.
type NotifiersConfig struct {
	Telegram TelegramConfig
	Ntfy     NtfyConfig
	Webhook  WebhookConfig
	Discord  DiscordConfig
	Email    EmailConfig
}

// TelegramConfig configures the Telegram notifier. BotToken and ChatID
// have no default: Load fails if they're missing while Telegram is
// enabled.
type TelegramConfig struct {
	Enabled  bool
	BotToken string
	ChatID   string
}

// NtfyConfig configures the ntfy notifier.
type NtfyConfig struct {
	Enabled bool
	Server  string
	Topic   string
}

// WebhookConfig configures the generic webhook notifier.
type WebhookConfig struct {
	Enabled bool
	URL     string
}

// DiscordConfig configures the Discord notifier. Webhook is the default
// channel's, used when the event names no channel and no route matches.
// Load fails if it or a route's webhook is missing while Discord is
// enabled.
type DiscordConfig struct {
	Enabled bool
	Webhook string
	Routes  []DiscordRoute

	// Channels holds the webhook of every NOTICOEL_DISCORD_WEBHOOK_<CHANNEL>
	// variable, by lowercase <CHANNEL>. An event can target any of them.
	Channels map[string]string
}

// EmailConfig configures the email (SMTP) notifier.
type EmailConfig struct {
	Enabled  bool
	Host     string
	Port     int
	Username string
	Password string
	From     string
}

// legacy mirrors the pre-2.0 config.yaml shape, where infrastructure
// settings lived in YAML instead of the environment. It exists only so
// that shape keeps working as a fallback; new deployments don't need a
// YAML file at all.
type legacy struct {
	Debug  bool `yaml:"debug"`
	Server struct {
		Host string `yaml:"host"`
		Port int    `yaml:"port"`
	} `yaml:"server"`
	Database struct {
		Path string `yaml:"path"`
	} `yaml:"database"`
	Notifiers struct {
		Telegram struct {
			Enabled bool `yaml:"enabled"`
		} `yaml:"telegram"`
		Ntfy struct {
			Enabled bool   `yaml:"enabled"`
			Server  string `yaml:"server"`
			Topic   string `yaml:"topic"`
		} `yaml:"ntfy"`
		Webhook struct {
			Enabled bool   `yaml:"enabled"`
			URL     string `yaml:"url"`
		} `yaml:"webhook"`
		Discord struct {
			Enabled bool   `yaml:"enabled"`
			Webhook string `yaml:"webhook"`
		} `yaml:"discord"`
		Email struct {
			Enabled  bool   `yaml:"enabled"`
			Host     string `yaml:"host"`
			Port     int    `yaml:"port"`
			Username string `yaml:"username"`
			Password string `yaml:"password"`
			From     string `yaml:"from"`
		} `yaml:"email"`
	} `yaml:"notifiers"`

	// Discord isn't legacy: it holds the routing rules, decoded
	// separately by parseDiscordRoutes.
	Discord yaml.Node `yaml:"discord"`
}

// defaults returns the value of every setting that neither the
// environment nor the YAML file provides.
func defaults() (l legacy) {
	l.Server.Host = "0.0.0.0"
	l.Server.Port = 8080
	l.Database.Path = "./data/noticoel.db"
	l.Notifiers.Telegram.Enabled = true
	l.Notifiers.Ntfy.Server = "https://ntfy.sh"
	l.Notifiers.Email.Port = 587

	return l
}

// loadLegacy reads the YAML file at path on top of the defaults, so a
// setting absent from the file keeps its default. A missing file is not
// an error.
func loadLegacy(path string) (legacy, error) {
	l := defaults()

	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return l, nil
		}

		return legacy{}, fmt.Errorf("read config: %w", err)
	}

	if err := yaml.Unmarshal(data, &l); err != nil {
		return legacy{}, fmt.Errorf("decode config: %w", err)
	}

	return l, nil
}

// Load builds the Config from environment variables, falling back to the
// optional legacy YAML file at path for any field whose environment
// variable isn't set, and to a hardcoded default after that.
func Load(path string) (*Config, error) {
	l, err := loadLegacy(path)
	if err != nil {
		return nil, err
	}

	discordRoutes, err := parseDiscordRoutes(l.Discord)
	if err != nil {
		return nil, err
	}

	cfg := &Config{
		Debug:    envBool("NOTICOEL_DEBUG", l.Debug),
		Instance: os.Getenv("NOTICOEL_INSTANCE"),
		Server: ServerConfig{
			Host: envString("NOTICOEL_SERVER_HOST", l.Server.Host),
			Port: envInt("NOTICOEL_SERVER_PORT", l.Server.Port),
		},
		Database: DatabaseConfig{
			Path: envString("NOTICOEL_DATABASE_PATH", l.Database.Path),
		},
		Notifiers: NotifiersConfig{
			Telegram: TelegramConfig{
				Enabled: envBool("NOTICOEL_TELEGRAM_ENABLED", l.Notifiers.Telegram.Enabled),
			},
			Ntfy: NtfyConfig{
				Enabled: envBool("NOTICOEL_NTFY_ENABLED", l.Notifiers.Ntfy.Enabled),
				Server:  envString("NOTICOEL_NTFY_SERVER", l.Notifiers.Ntfy.Server),
				Topic:   envString("NOTICOEL_NTFY_TOPIC", l.Notifiers.Ntfy.Topic),
			},
			Webhook: WebhookConfig{
				Enabled: envBool("NOTICOEL_WEBHOOK_ENABLED", l.Notifiers.Webhook.Enabled),
				URL:     envString("NOTICOEL_WEBHOOK_URL", l.Notifiers.Webhook.URL),
			},
			Discord: DiscordConfig{
				Enabled: envBool("NOTICOEL_DISCORD_ENABLED", l.Notifiers.Discord.Enabled),
				Webhook: envString("NOTICOEL_DISCORD_WEBHOOK", l.Notifiers.Discord.Webhook),
				Routes:  discordRoutes,
			},
			Email: EmailConfig{
				Enabled:  envBool("NOTICOEL_EMAIL_ENABLED", l.Notifiers.Email.Enabled),
				Host:     envString("NOTICOEL_EMAIL_HOST", l.Notifiers.Email.Host),
				Port:     envInt("NOTICOEL_EMAIL_PORT", l.Notifiers.Email.Port),
				Username: envString("NOTICOEL_EMAIL_USERNAME", l.Notifiers.Email.Username),
				Password: envString("NOTICOEL_EMAIL_PASSWORD", l.Notifiers.Email.Password),
				From:     envString("NOTICOEL_EMAIL_FROM", l.Notifiers.Email.From),
			},
		},
	}

	cfg.Auth.Token = os.Getenv("NOTICOEL_AUTH_TOKEN")
	if cfg.Auth.Token == "" {
		return nil, errors.New("NOTICOEL_AUTH_TOKEN environment variable is required")
	}

	if cfg.Notifiers.Telegram.Enabled {
		cfg.Notifiers.Telegram.BotToken = os.Getenv("NOTICOEL_TELEGRAM_BOT_TOKEN")
		cfg.Notifiers.Telegram.ChatID = os.Getenv("NOTICOEL_TELEGRAM_CHAT_ID")

		if cfg.Notifiers.Telegram.BotToken == "" || cfg.Notifiers.Telegram.ChatID == "" {
			return nil, errors.New("NOTICOEL_TELEGRAM_BOT_TOKEN and NOTICOEL_TELEGRAM_CHAT_ID environment variables are required when Telegram is enabled")
		}
	}

	if cfg.Notifiers.Discord.Enabled {
		if err := loadDiscordWebhooks(&cfg.Notifiers.Discord); err != nil {
			return nil, err
		}
	}

	return cfg, nil
}

// envString returns the environment variable's value, or def if unset.
func envString(key, def string) string {
	if v, ok := os.LookupEnv(key); ok {
		return v
	}

	return def
}

// envBool returns the environment variable parsed as a bool, or def if
// unset or unparseable.
func envBool(key string, def bool) bool {
	v, ok := os.LookupEnv(key)
	if !ok {
		return def
	}

	b, err := strconv.ParseBool(v)
	if err != nil {
		return def
	}

	return b
}

// envInt returns the environment variable parsed as an int, or def if
// unset or unparseable.
func envInt(key string, def int) int {
	v, ok := os.LookupEnv(key)
	if !ok {
		return def
	}

	n, err := strconv.Atoi(v)
	if err != nil {
		return def
	}

	return n
}

package config

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// load runs Load on a file containing yaml, with only the auth token and
// env set. An empty yaml means no file.
func load(t *testing.T, yaml string, env map[string]string) (*Config, error) {
	t.Helper()

	for _, kv := range os.Environ() {
		if key, _, _ := strings.Cut(kv, "="); strings.HasPrefix(key, "NOTICOEL_") {
			t.Setenv(key, "") // restores the original value after the test
			_ = os.Unsetenv(key)
		}
	}

	t.Setenv("NOTICOEL_AUTH_TOKEN", "token")

	for k, v := range env {
		t.Setenv(k, v)
	}

	path := filepath.Join(t.TempDir(), "config.yaml")

	if yaml != "" {
		if err := os.WriteFile(path, []byte(yaml), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	return Load(path)
}

func discordEnv(extra ...string) map[string]string {
	env := map[string]string{
		"NOTICOEL_TELEGRAM_ENABLED": "false",
		"NOTICOEL_DISCORD_ENABLED":  "true",
		"NOTICOEL_DISCORD_WEBHOOK":  "default-url",
	}

	for i := 0; i < len(extra); i += 2 {
		env[extra[i]] = extra[i+1]
	}

	return env
}

func TestLoadDiscordRequiresWebhook(t *testing.T) {
	if _, err := load(t, "", discordEnv("NOTICOEL_DISCORD_WEBHOOK", "")); err == nil {
		t.Fatal("expected an error when Discord is enabled without a webhook")
	}
}

func TestLoadDiscordRoutes(t *testing.T) {
	cfg, err := load(t, `
discord:
  routes:
    - channel: ci-cd
      match: { category: ci }
    - channel: alerts
      match:
        source: shop
        severity: [error, critical]
`, discordEnv("NOTICOEL_DISCORD_WEBHOOK_CI_CD", "ci-url", "NOTICOEL_DISCORD_WEBHOOK_ALERTS", "alerts-url",
		"NOTICOEL_DISCORD_WEBHOOK_UNROUTED", "unrouted-url", "NOTICOEL_DISCORD_WEBHOOK_EMPTY", ""))
	if err != nil {
		t.Fatal(err)
	}

	want := DiscordConfig{
		Enabled: true,
		Webhook: "default-url",
		Routes: []DiscordRoute{
			{"ci-cd", "ci-url", DiscordMatch{Category: []string{"ci"}}},
			{"alerts", "alerts-url", DiscordMatch{Source: []string{"shop"}, Severity: []string{"error", "critical"}}},
		},
		Channels: map[string]string{"ci_cd": "ci-url", "alerts": "alerts-url", "unrouted": "unrouted-url"},
	}
	if !reflect.DeepEqual(cfg.Notifiers.Discord, want) {
		t.Errorf("got %+v, want %+v", cfg.Notifiers.Discord, want)
	}
}

func TestLoadRejectsInvalidDiscordRoutes(t *testing.T) {
	for name, tt := range map[string]struct{ route, want string }{
		"missing webhook":  {"{channel: ci, match: {category: ci}}", "NOTICOEL_DISCORD_WEBHOOK_CI"},
		"invalid channel":  {"{channel: 'c i', match: {category: ci}}", "channel must"},
		"empty match":      {"{channel: ci}", "at least one"},
		"unknown key":      {"{channel: ci, match: {category: ci, tipe: x}}", "tipe"},
		"unknown severity": {"{channel: ci, match: {severity: fatal}}", "fatal"},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := load(t, "discord:\n  routes:\n    - "+tt.route+"\n", discordEnv())
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("got error %v, want it to mention %q", err, tt.want)
			}
		})
	}
}

func TestLoadIgnoresRouteWebhooksWhenDiscordDisabled(t *testing.T) {
	_, err := load(t, "discord:\n  routes:\n    - {channel: ci, match: {category: ci}}\n",
		map[string]string{"NOTICOEL_TELEGRAM_ENABLED": "false"})
	if err != nil {
		t.Fatal(err)
	}
}

func TestLoadPartialFileKeepsDefaults(t *testing.T) {
	telegram := map[string]string{"NOTICOEL_TELEGRAM_BOT_TOKEN": "t", "NOTICOEL_TELEGRAM_CHAT_ID": "1"}

	want, err := load(t, "", telegram)
	if err != nil {
		t.Fatal(err)
	}

	want.Server.Host = "127.0.0.1"

	got, err := load(t, "server:\n  host: 127.0.0.1\n", telegram)
	if err != nil {
		t.Fatal(err)
	}

	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

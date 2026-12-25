package config

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"regexp"
	"slices"
	"strings"

	"gopkg.in/yaml.v3"
)

const discordWebhookEnv = "NOTICOEL_DISCORD_WEBHOOK"

var (
	channelName = regexp.MustCompile(`^[A-Za-z0-9_-]+$`)

	// severities mirrors event.Severity: a typo here would make a route
	// silently never match.
	severities = []string{"info", "warning", "error", "critical"}
)

// DiscordRoute sends the events selected by Match to a channel's webhook.
type DiscordRoute struct {
	Channel string
	Webhook string
	Match   DiscordMatch
}

// DiscordMatch selects events. Every non-empty field must match (AND),
// each through any of its values (OR). "*" matches any sequence of
// characters.
type DiscordMatch struct {
	Source   []string
	Category []string
	Type     []string
	Severity []string
}

// discordFile is the `discord:` section of the YAML file.
type discordFile struct {
	Routes []struct {
		Channel string `yaml:"channel"`
		Match   struct {
			Source   stringList `yaml:"source"`
			Category stringList `yaml:"category"`
			Type     stringList `yaml:"type"`
			Severity stringList `yaml:"severity"`
		} `yaml:"match"`
	} `yaml:"routes"`
}

// stringList accepts either a single YAML string or a list of strings.
type stringList []string

func (l *stringList) UnmarshalYAML(node *yaml.Node) error {
	if node.Kind == yaml.ScalarNode {
		*l = stringList{node.Value}
		return nil
	}

	return node.Decode((*[]string)(l))
}

// parseDiscordRoutes decodes and validates the `discord:` section. Unknown
// keys are rejected: a misspelled criterion would otherwise be ignored and
// widen the route.
func parseDiscordRoutes(section yaml.Node) ([]DiscordRoute, error) {
	if section.IsZero() {
		return nil, nil
	}

	data, err := yaml.Marshal(&section)
	if err != nil {
		return nil, fmt.Errorf("decode discord config: %w", err)
	}

	var file discordFile

	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)

	if err := dec.Decode(&file); err != nil {
		return nil, fmt.Errorf("decode discord config: %w", err)
	}

	routes := make([]DiscordRoute, 0, len(file.Routes))

	for i, r := range file.Routes {
		if !channelName.MatchString(r.Channel) {
			return nil, fmt.Errorf("discord route %d: channel must contain only letters, digits, - and _ (got %q)", i+1, r.Channel)
		}

		m := r.Match
		if len(m.Source)+len(m.Category)+len(m.Type)+len(m.Severity) == 0 {
			return nil, fmt.Errorf("discord route %d (%s): match needs at least one of source, category, type, severity", i+1, r.Channel)
		}

		for _, s := range m.Severity {
			if !slices.Contains(severities, s) {
				return nil, fmt.Errorf("discord route %d (%s): severity must be one of: %s (got %q)", i+1, r.Channel, strings.Join(severities, ", "), s)
			}
		}

		routes = append(routes, DiscordRoute{
			Channel: r.Channel,
			Match: DiscordMatch{
				Source:   m.Source,
				Category: m.Category,
				Type:     m.Type,
				Severity: m.Severity,
			},
		})
	}

	return routes, nil
}

// loadDiscordWebhooks checks the default webhook, then reads each
// channel's from the environment and fills in the routes'.
func loadDiscordWebhooks(cfg *DiscordConfig) error {
	if cfg.Webhook == "" {
		return errors.New(discordWebhookEnv + " environment variable is required when Discord is enabled")
	}

	cfg.Channels = make(map[string]string)

	for _, kv := range os.Environ() {
		key, webhook, _ := strings.Cut(kv, "=")
		if name, ok := strings.CutPrefix(key, discordWebhookEnv+"_"); ok && name != "" && webhook != "" {
			cfg.Channels[strings.ToLower(name)] = webhook
		}
	}

	for i := range cfg.Routes {
		route := &cfg.Routes[i]
		key := channelWebhookEnv(route.Channel)

		route.Webhook = os.Getenv(key)
		if route.Webhook == "" {
			return fmt.Errorf("%s environment variable is required by the Discord route to channel %q", key, route.Channel)
		}
	}

	return nil
}

// channelWebhookEnv returns the variable holding a channel's webhook URL,
// e.g. NOTICOEL_DISCORD_WEBHOOK_CI_CD for "ci-cd".
func channelWebhookEnv(channel string) string {
	return discordWebhookEnv + "_" + strings.ToUpper(strings.ReplaceAll(channel, "-", "_"))
}

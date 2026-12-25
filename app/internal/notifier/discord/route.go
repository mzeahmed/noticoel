package discord

import (
	"regexp"
	"strings"

	"github.com/mzeahmed/noticoel/internal/notifier"
)

// Route sends the events selected by Match to a channel's webhook.
type Route struct {
	Channel string
	Webhook string
	Match   Match
}

// Match selects events. Every non-empty field must match (AND), each
// through any of its patterns (OR). "*" matches any sequence of
// characters.
type Match struct {
	Source   []string
	Category []string
	Type     []string
	Severity []string
}

func (m Match) matches(msg notifier.Message) bool {
	return matchesAny(m.Source, msg.Source) &&
		matchesAny(m.Category, msg.Category) &&
		matchesAny(m.Type, msg.Type) &&
		matchesAny(m.Severity, msg.Severity)
}

// matchesAny reports whether value matches one of patterns. No pattern
// means no constraint.
func matchesAny(patterns []string, value string) bool {
	if len(patterns) == 0 {
		return true
	}

	for _, p := range patterns {
		expr := strings.ReplaceAll(regexp.QuoteMeta(p), `\*`, ".*")
		if regexp.MustCompile(`(?s)^` + expr + `$`).MatchString(value) {
			return true
		}
	}

	return false
}

type target struct {
	channel string
	webhook string
}

// defaultChannel is the name of the channel behind Config.Webhook.
const defaultChannel = "default"

// channelWebhook returns the webhook of a channel targeted by name.
func (c Config) channelWebhook(name string) (string, bool) {
	key := strings.ToLower(strings.ReplaceAll(name, "-", "_"))

	if webhook, ok := c.Channels[key]; ok {
		return webhook, true
	}

	if key == defaultChannel {
		return c.Webhook, true
	}

	return "", false
}

// targets returns the channels msg goes to: those it is meant for, or the
// default channel when there are none.
func (c Config) targets(msg notifier.Message) []target {
	if targets := c.claimedTargets(msg); len(targets) > 0 {
		return targets
	}

	return []target{{defaultChannel, c.Webhook}}
}

// claimedTargets returns the channels msg is meant for: the one it names if
// any, else those of every matching route, each webhook at most once.
func (c Config) claimedTargets(msg notifier.Message) []target {
	if msg.DiscordChannel != "" {
		if webhook, ok := c.channelWebhook(msg.DiscordChannel); ok {
			return []target{{msg.DiscordChannel, webhook}}
		}
	}

	var targets []target

	seen := make(map[string]bool)

	for _, r := range c.Routes {
		if seen[r.Webhook] || !r.Match.matches(msg) {
			continue
		}

		seen[r.Webhook] = true
		targets = append(targets, target{r.Channel, r.Webhook})
	}

	return targets
}

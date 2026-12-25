package discord

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/mzeahmed/noticoel/internal/notifier"
)

// Discord rejects the whole message when an embed exceeds these limits,
// counted in characters.
const (
	maxAuthorLength      = 256
	maxTitleLength       = 256
	maxDescriptionLength = 4096
)

const (
	colorInfo     = 0x3498DB // blue
	colorWarning  = 0xE67E22 // orange
	colorError    = 0xE74C3C // red
	colorCritical = 0x992D22 // dark red
	colorDefault  = 0x95A5A6 // grey
)

type Notifier struct {
	client *http.Client
	config Config
}

type webhookRequest struct {
	Embeds          []embed         `json:"embeds"`
	AllowedMentions allowedMentions `json:"allowed_mentions"`
}

type embed struct {
	Author      author `json:"author"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Color       int    `json:"color"`
}

// author is the line above the title. It shows the event's origin,
// so that producers sharing a channel can be told apart.
type author struct {
	Name string `json:"name"`
}

// allowedMentions with an empty (non-null) Parse list disables every
// mention, so an event containing "@everyone" can't ping the server.
type allowedMentions struct {
	Parse []string `json:"parse"`
}

func New(cfg Config) *Notifier {
	return &Notifier{
		config: cfg,
		client: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

func (n *Notifier) Name() string {
	return "discord"
}

// Validate rejects messages targeting an unknown channel.
func (n *Notifier) Validate(msg notifier.Message) error {
	if msg.DiscordChannel == "" {
		return nil
	}

	if _, ok := n.config.channelWebhook(msg.DiscordChannel); !ok {
		return fmt.Errorf("unknown discord_channel %q", msg.DiscordChannel)
	}

	return nil
}

// Claims reports whether msg is meant for Discord: it names a channel, or
// matches a route.
func (n *Notifier) Claims(msg notifier.Message) bool {
	return len(n.config.claimedTargets(msg)) > 0
}

// Notify sends msg to every channel it is routed to, concurrently. It
// succeeds only if all of them accept it.
func (n *Notifier) Notify(ctx context.Context, msg notifier.Message) notifier.Result {
	err := n.notify(ctx, msg)

	return notifier.Result{
		Notifier: n.Name(),
		Success:  err == nil,
		Error:    err,
		SentAt:   time.Now(),
	}
}

func (n *Notifier) notify(ctx context.Context, msg notifier.Message) error {
	payload, err := json.Marshal(webhookRequest{
		Embeds: []embed{{
			Author:      author{Name: truncate(msg.Origin(), maxAuthorLength)},
			Title:       truncate(fmt.Sprintf("[%s] %s", msg.Severity, msg.Title), maxTitleLength),
			Description: truncate(msg.Message, maxDescriptionLength),
			Color:       severityColor(msg.Severity),
		}},
		AllowedMentions: allowedMentions{Parse: []string{}},
	})
	if err != nil {
		return err
	}

	targets := n.config.targets(msg)

	// Same pattern as Dispatcher.Dispatch, where it is explained in detail:
	// one goroutine per channel, each writing to its own slot of errs. A slot
	// stays nil when the delivery succeeds.
	errs := make([]error, len(targets))

	var wg sync.WaitGroup
	for i, t := range targets {
		wg.Go(func() {
			if err := n.send(ctx, t.webhook, payload); err != nil {
				errs[i] = fmt.Errorf("channel %s: %w", t.channel, err)
			}
		})
	}
	wg.Wait() // until every channel has answered or timed out

	// Join ignores the nil errors, and returns nil if there are only those.
	return errors.Join(errs...)
}

// send posts payload to webhook. It runs in its own goroutine, out of reach
// of the dispatcher's recover: it needs its own, or a panic here would crash
// the process.
func (n *Notifier) send(ctx context.Context, webhook string, payload []byte) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("panic: %v", r)
		}
	}()

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, webhook, bytes.NewReader(payload))
	if err != nil {
		return notifier.WithoutURL(err)
	}

	req.Header.Set("Content-Type", "application/json")

	resp, err := n.client.Do(req)
	if err != nil {
		return notifier.WithoutURL(err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode >= 300 {
		return errors.New(resp.Status)
	}

	return nil
}

// severityColor maps an event severity to the embed's accent color.
func severityColor(severity string) int {
	switch severity {
	case "info":
		return colorInfo
	case "warning":
		return colorWarning
	case "error":
		return colorError
	case "critical":
		return colorCritical
	default:
		return colorDefault
	}
}

// truncate shortens s to at most limit characters, ending it with an
// ellipsis when something was cut.
func truncate(s string, limit int) string {
	runes := []rune(s)
	if len(runes) <= limit {
		return s
	}

	return string(runes[:limit-1]) + "…"
}

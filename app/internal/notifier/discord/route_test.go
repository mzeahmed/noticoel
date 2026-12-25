package discord

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/mzeahmed/noticoel/internal/notifier"
)

func TestTargets(t *testing.T) {
	cfg := Config{
		Webhook:  "default-url",
		Channels: map[string]string{"ci_cd": "cd-url", "alerts": "alerts-url"},
		Routes: []Route{
			{"ci", "ci-url", Match{Category: []string{"ci"}}},
			{"billing", "billing-url", Match{Type: []string{"subscription.*", "invoice.paid"}}},
			{"alerts", "alerts-url", Match{Severity: []string{"error", "critical"}}},
			{"alerts", "alerts-url", Match{Source: []string{"monitoring"}}},
			{"shop", "shop-url", Match{Source: []string{"shop/*"}, Severity: []string{"warning"}}},
		},
	}

	for _, tt := range []struct {
		name string
		msg  notifier.Message
		want []string
	}{
		{"no match", notifier.Message{Source: "app", Type: "user.login", Severity: "info"}, []string{"default"}},
		{"exact", notifier.Message{Category: "ci", Severity: "info"}, []string{"ci"}},
		{"exact is not a prefix", notifier.Message{Category: "cicd"}, []string{"default"}},
		{"wildcard", notifier.Message{Type: "subscription.created"}, []string{"billing"}},
		{"dot is literal", notifier.Message{Type: "subscriptionXcreated"}, []string{"default"}},
		{"second value", notifier.Message{Type: "invoice.paid"}, []string{"billing"}},
		{"several routes", notifier.Message{Category: "ci", Severity: "error"}, []string{"ci", "alerts"}},
		{"same channel once", notifier.Message{Source: "monitoring", Severity: "critical"}, []string{"alerts"}},
		{"all criteria met", notifier.Message{Source: "shop/fr", Severity: "warning"}, []string{"shop"}},
		{"targeted channel overrides routes", notifier.Message{Category: "ci", DiscordChannel: "alerts"}, []string{"alerts"}},
		{"targeted name is normalized", notifier.Message{DiscordChannel: "CI-CD"}, []string{"CI-CD"}},
		{"targeted default overrides routes", notifier.Message{Category: "ci", DiscordChannel: "default"}, []string{"default"}},
		{"one criterion missed", notifier.Message{Source: "shop/fr", Severity: "info"}, []string{"default"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var got []string
			for _, target := range cfg.targets(tt.msg) {
				got = append(got, target.channel)
			}

			if !slices.Equal(got, tt.want) {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestNotifyReportsFailingChannelOnly(t *testing.T) {
	var (
		mu    sync.Mutex
		paths []string
	)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.Copy(io.Discard, r.Body)

		mu.Lock()
		paths = append(paths, r.URL.Path)
		mu.Unlock()

		if r.URL.Path == "/broken" {
			w.WriteHeader(http.StatusNotFound)
			return
		}

		w.WriteHeader(http.StatusNoContent)
	}))
	defer srv.Close()

	match := Match{Category: []string{"ci"}}

	result := New(Config{
		Webhook: srv.URL + "/default",
		Routes: []Route{
			{"broken", srv.URL + "/broken", match},
			{"working", srv.URL + "/working", match},
		},
	}).Notify(context.Background(), notifier.Message{Category: "ci"})

	slices.Sort(paths)
	if !slices.Equal(paths, []string{"/broken", "/working"}) {
		t.Errorf("called %v", paths)
	}

	if result.Success || result.Error == nil {
		t.Fatalf("expected a failure, got %+v", result)
	}

	if got := result.Error.Error(); !strings.Contains(got, "channel broken: 404 Not Found") || strings.Contains(got, "working") {
		t.Errorf("unexpected error: %s", got)
	}
}

func TestValidateTargetedChannel(t *testing.T) {
	n := New(Config{Webhook: "default-url", Channels: map[string]string{"ci": "ci-url"}})

	for channel, valid := range map[string]bool{"": true, "ci": true, "default": true, "typo": false} {
		if err := n.Validate(notifier.Message{DiscordChannel: channel}); (err == nil) != valid {
			t.Errorf("Validate(%q) = %v, want valid = %t", channel, err, valid)
		}
	}
}

type panickingTransport struct{}

func (panickingTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	if r.URL.Path == "/broken" {
		panic("boom")
	}

	return &http.Response{StatusCode: http.StatusNoContent, Body: http.NoBody}, nil
}

func TestNotifyRecoversFromPanic(t *testing.T) {
	match := Match{Category: []string{"ci"}}

	n := New(Config{Routes: []Route{
		{"broken", "http://discord.example/broken", match},
		{"working", "http://discord.example/working", match},
	}})
	n.client.Transport = panickingTransport{}

	result := n.Notify(context.Background(), notifier.Message{Category: "ci"})

	if result.Success || result.Error == nil || result.Error.Error() != "channel broken: panic: boom" {
		t.Errorf("unexpected result: %+v", result)
	}
}

func TestClaims(t *testing.T) {
	// The dispatcher looks for this interface: losing it would go unnoticed.
	var n notifier.Claimer = New(Config{
		Webhook:  "default-url",
		Channels: map[string]string{"ci": "ci-url"},
		Routes:   []Route{{"alerts", "alerts-url", Match{Severity: []string{"error"}}}},
	})

	for _, tt := range []struct {
		name string
		msg  notifier.Message
		want bool
	}{
		{"named channel", notifier.Message{DiscordChannel: "ci"}, true},
		{"default channel named explicitly", notifier.Message{DiscordChannel: "default"}, true},
		{"matching route", notifier.Message{Severity: "error"}, true},
		{"neither", notifier.Message{Severity: "info"}, false},
	} {
		if got := n.Claims(tt.msg); got != tt.want {
			t.Errorf("%s: got %t, want %t", tt.name, got, tt.want)
		}
	}
}

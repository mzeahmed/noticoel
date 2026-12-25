package notifier

import "testing"

func TestOrigin(t *testing.T) {
	for _, tt := range []struct {
		msg  Message
		want string
	}{
		{Message{Source: "forgejo"}, "forgejo"},
		{Message{Source: "forgejo", Repository: "acme/app"}, "forgejo · acme/app"},
		{Message{Source: "forgejo", Instance: "local"}, "[local] forgejo"},
		{Message{Source: "forgejo", Instance: "local", Repository: "acme/app"}, "[local] forgejo · acme/app"},
	} {
		if got := tt.msg.Origin(); got != tt.want {
			t.Errorf("Origin() = %q, want %q", got, tt.want)
		}
	}
}

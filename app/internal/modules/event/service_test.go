package event

import "testing"

func TestRepository(t *testing.T) {
	for _, tt := range []struct {
		metadata map[string]string
		want     string
	}{
		{nil, ""},
		{map[string]string{"repository": "acme/app"}, "acme/app"},
		{map[string]string{"project": "acme/app"}, "acme/app"},
		{map[string]string{"repository": "acme/app", "project": "other"}, "acme/app"},
	} {
		if got := repository(tt.metadata); got != tt.want {
			t.Errorf("repository(%v) = %q, want %q", tt.metadata, got, tt.want)
		}
	}
}

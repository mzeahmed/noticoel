package notifier

import (
	"errors"
	"net/url"
)

// WithoutURL strips the request URL from net/http errors. Results are
// logged, and notifier URLs often contain a secret (bot token, webhook
// token).
func WithoutURL(err error) error {
	var urlErr *url.Error
	if errors.As(err, &urlErr) {
		return urlErr.Err
	}

	return err
}

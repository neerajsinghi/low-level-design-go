// Package functionaloptions configures a value with optional, validated
// settings while keeping the zero-configuration call short.
package functionaloptions

import (
	"errors"
	"time"
)

// Client is an example of something with many optional settings.
type Client struct {
	addr    string
	timeout time.Duration
	retries int
}

// Option changes one setting and may reject a bad value.
type Option func(*Client) error

// WithTimeout sets the per-request timeout.
func WithTimeout(d time.Duration) Option {
	return func(c *Client) error {
		if d <= 0 {
			return errors.New("functionaloptions: timeout must be positive")
		}
		c.timeout = d
		return nil
	}
}

// WithRetries sets how many times a failed request is retried.
func WithRetries(n int) Option {
	return func(c *Client) error {
		if n < 0 {
			return errors.New("functionaloptions: retries cannot be negative")
		}
		c.retries = n
		return nil
	}
}

// New applies options over the defaults in order. All errors are reported
// together, and no half-configured client is returned.
func New(addr string, opts ...Option) (*Client, error) {
	c := &Client{addr: addr, timeout: 5 * time.Second, retries: 2}
	var errs []error
	if addr == "" {
		errs = append(errs, errors.New("functionaloptions: address is required"))
	}
	for _, o := range opts {
		errs = append(errs, o(c))
	}
	if err := errors.Join(errs...); err != nil {
		return nil, err
	}
	return c, nil
}

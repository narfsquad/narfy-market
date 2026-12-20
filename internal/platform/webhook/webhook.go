// Package webhook delivers text messages to one external HTTP endpoint, e.g. a
// Discord bot. Delivery happens in the background, so a slow or broken
// receiver never holds up a request.
package webhook

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"sync"
	"time"
)

const attemptTimeout = 5 * time.Second

// defaultBackoff are the pauses between attempts, one more attempt than pauses.
var defaultBackoff = []time.Duration{time.Second, 5 * time.Second}

type Config struct {
	// URL receives the messages as POST requests.
	URL string
	// TokenHeader is the name of the header that carries Token.
	TokenHeader string
	Token       string
}

type payload struct {
	Text string `json:"text"`
}

// Client sends messages. A nil client drops them.
type Client struct {
	cfg     Config
	http    *http.Client
	backoff []time.Duration
	pending sync.WaitGroup
}

// New returns nil when no URL is configured.
func New(cfg Config) *Client {
	if cfg.URL == "" {
		return nil
	}
	return &Client{
		cfg: cfg,
		http: &http.Client{
			Timeout: attemptTimeout,
			// Go forwards custom headers when following redirects, which
			// would hand the token to whatever host we are redirected to.
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		},
		backoff: defaultBackoff,
	}
}

// Send delivers a message in the background. Failures are logged.
func (c *Client) Send(ctx context.Context, text string) {
	if c == nil {
		return
	}
	body, err := json.Marshal(payload{Text: text})
	if err != nil {
		slog.ErrorContext(ctx, "encode webhook", "error", err)
		return
	}
	// The request that caused the message may be long gone before it is delivered.
	ctx = context.WithoutCancel(ctx)
	c.pending.Go(func() {
		if err := c.deliver(ctx, body); err != nil {
			slog.ErrorContext(ctx, "webhook not delivered", "text", text, "error", err)
			return
		}
		slog.DebugContext(ctx, "webhook delivered", "text", text)
	})
}

// Wait blocks until all messages are delivered or given up, at most for timeout.
// Nothing may be sent anymore once it is called.
func (c *Client) Wait(timeout time.Duration) {
	if c == nil {
		return
	}
	done := make(chan struct{})
	go func() {
		c.pending.Wait()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(timeout):
		slog.Warn("gave up waiting for pending webhooks")
	}
}

func (c *Client) deliver(ctx context.Context, body []byte) error {
	for attempt := 0; ; attempt++ {
		retry, err := c.post(ctx, body)
		if err == nil {
			return nil
		}
		if !retry || attempt == len(c.backoff) {
			return err
		}
		time.Sleep(c.backoff[attempt])
	}
}

// post makes one attempt and reports whether a failure is worth retrying.
func (c *Client) post(ctx context.Context, body []byte) (retry bool, err error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.cfg.URL, bytes.NewReader(body))
	if err != nil {
		return false, fmt.Errorf("build request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "narfy-market")
	req.Header.Set(c.cfg.TokenHeader, c.cfg.Token)

	resp, err := c.http.Do(req)
	if err != nil {
		// Keep the URL out of the logs, it may contain secrets.
		var urlErr *url.Error
		if errors.As(err, &urlErr) {
			err = urlErr.Err
		}
		return true, err
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 64<<10))

	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		return false, nil
	}
	retry = resp.StatusCode >= 500 || resp.StatusCode == http.StatusTooManyRequests
	return retry, fmt.Errorf("unexpected status %d", resp.StatusCode)
}

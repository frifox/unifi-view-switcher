// Package protect is a small client for the UniFi Protect integration API.
// See doc/README.md for behaviour that differs from the official docs.
package protect

import (
	"bytes"
	"context"
	"crypto/sha256"
	"crypto/tls"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

const basePath = "/proxy/protect/integration/v1/"

// Requests allowed per window: switching may use more of the console's limit
// than the UI, so that browsing snapshots never delays a switch.
const (
	switchBudget     = 8
	backgroundBudget = 4
)

type Client struct {
	host, key string
	http      *http.Client // for requests, with a timeout
	ws        *http.Client // for WebSockets, which must not time out

	mu     sync.Mutex
	recent []time.Time // request times, for the rate limit
}

func New(host, apiKey, fingerprint string) *Client {
	want := strings.ToLower(strings.ReplaceAll(fingerprint, ":", ""))
	// The console uses a self-signed certificate: pin it instead of verifying a chain.
	tlsCfg := &tls.Config{InsecureSkipVerify: true}
	if want != "" {
		tlsCfg.VerifyConnection = func(cs tls.ConnectionState) error {
			if len(cs.PeerCertificates) == 0 {
				return errors.New("no server certificate")
			}
			sum := sha256.Sum256(cs.PeerCertificates[0].Raw)
			if got := hex.EncodeToString(sum[:]); got != want {
				return fmt.Errorf("certificate fingerprint %s does not match the pinned one", got)
			}
			return nil
		}
	}
	tr := &http.Transport{TLSClientConfig: tlsCfg, MaxIdleConnsPerHost: 4, IdleConnTimeout: 5 * time.Minute}
	return &Client{
		host: host, key: apiKey,
		http: &http.Client{Transport: tr, Timeout: 5 * time.Second, CheckRedirect: noRedirect},
		ws:   &http.Client{Transport: tr.Clone(), CheckRedirect: noRedirect},
	}
}

// A redirect would send the API key wherever it points.
func noRedirect(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }

// throttle keeps under the console's limit of 10 requests per second.
func (c *Client) throttle(ctx context.Context, max int) error {
	const window = 1100 * time.Millisecond
	for {
		c.mu.Lock()
		now := time.Now()
		for len(c.recent) > 0 && now.Sub(c.recent[0]) >= window {
			c.recent = c.recent[1:]
		}
		if len(c.recent) < max {
			c.recent = append(c.recent, now)
			c.mu.Unlock()
			return nil
		}
		wait := window - now.Sub(c.recent[len(c.recent)-max])
		c.mu.Unlock()
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(wait):
		}
	}
}

// StatusError is a non-2xx reply.
type StatusError struct {
	Code int
	Body string
}

func (e *StatusError) Error() string { return fmt.Sprintf("HTTP %d: %s", e.Code, e.Body) }

// do performs a request. A read refused for exceeding the console's limit,
// which other users of the key share, is tried once more.
func (c *Client) do(ctx context.Context, method, path string, in, out any) error {
	err := c.once(ctx, method, path, in, out)
	var status *StatusError
	if method != http.MethodGet || !errors.As(err, &status) || status.Code != http.StatusTooManyRequests {
		return err
	}
	select {
	case <-ctx.Done():
		return err
	case <-time.After(1100 * time.Millisecond):
	}
	return c.once(ctx, method, path, in, out)
}

func (c *Client) once(ctx context.Context, method, path string, in, out any) error {
	if err := c.throttle(ctx, switchBudget); err != nil {
		return err
	}
	var body io.Reader
	if in != nil {
		b, err := json.Marshal(in)
		if err != nil {
			return err
		}
		body = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, "https://"+c.host+basePath+path, body)
	if err != nil {
		return err
	}
	req.Header.Set("X-Api-Key", c.key)
	req.Header.Set("Accept", "application/json")
	if in != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return err
	}
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return fmt.Errorf("%s %s: %w", method, path, &StatusError{resp.StatusCode, truncate(data)})
	}
	// Some wrong paths answer 200 with the UniFi OS web page.
	if ct := resp.Header.Get("Content-Type"); !strings.HasPrefix(ct, "application/json") {
		return fmt.Errorf("%s %s: expected JSON, got %q", method, path, ct)
	}
	if out == nil {
		return nil
	}
	if err := json.Unmarshal(data, out); err != nil {
		return fmt.Errorf("%s %s: %w", method, path, err)
	}
	return nil
}

// Snapshot returns a camera's current picture as JPEG.
func (c *Client) Snapshot(ctx context.Context, cameraID string) ([]byte, error) {
	if err := c.throttle(ctx, backgroundBudget); err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, "GET", "https://"+c.host+basePath+"cameras/"+url.PathEscape(cameraID)+"/snapshot", nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("X-Api-Key", c.key)
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 || resp.Header.Get("Content-Type") != "image/jpeg" {
		return nil, &StatusError{resp.StatusCode, "no snapshot"}
	}
	return io.ReadAll(io.LimitReader(resp.Body, 8<<20))
}

func truncate(b []byte) string {
	if len(b) > 300 {
		b = b[:300]
	}
	return string(b)
}

package protect

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"time"

	"github.com/coder/websocket"
)

// Event is one message from the event stream.
type Event struct {
	Kind             string   // "add" or "update"
	ID               string   `json:"id"`
	Type             string   `json:"type"`
	Device           string   `json:"device"`
	Start            int64    `json:"start"` // Unix milliseconds
	End              *int64   `json:"end"`
	SmartDetectTypes []string `json:"smartDetectTypes"`
}

// Subscribe reads the event stream until ctx ends, reconnecting as needed.
// connected is called with true after each connect and false after each loss.
func (c *Client) Subscribe(ctx context.Context, connected func(bool), handle func(Event)) {
	backoff := time.Second
	for ctx.Err() == nil {
		started := time.Now()
		err := c.stream(ctx, connected, handle)
		if ctx.Err() != nil {
			return
		}
		connected(false)
		if time.Since(started) > time.Minute {
			backoff = time.Second
		}
		slog.Warn("event stream lost", "err", err, "retry_in", backoff)
		select {
		case <-ctx.Done():
			return
		case <-time.After(backoff):
		}
		backoff = min(backoff*2, 30*time.Second)
	}
}

func (c *Client) stream(ctx context.Context, connected func(bool), handle func(Event)) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	dialCtx, dialCancel := context.WithTimeout(ctx, 10*time.Second)
	defer dialCancel()
	conn, _, err := websocket.Dial(dialCtx, "wss://"+c.host+basePath+"subscribe/events", &websocket.DialOptions{
		HTTPClient: c.ws,
		HTTPHeader: http.Header{"X-Api-Key": {c.key}},
	})
	if err != nil {
		return err
	}
	defer conn.CloseNow()
	conn.SetReadLimit(4 << 20)
	connected(true)

	// Pings detect a dead connection while the stream is quiet.
	go func() {
		t := time.NewTicker(20 * time.Second)
		defer t.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-t.C:
				pctx, pcancel := context.WithTimeout(ctx, 10*time.Second)
				err := conn.Ping(pctx)
				pcancel()
				if err != nil {
					cancel()
					return
				}
			}
		}
	}()

	for {
		_, data, err := conn.Read(ctx)
		if err != nil {
			return err
		}
		var msg struct {
			Type string `json:"type"`
			Item Event  `json:"item"`
		}
		if err := json.Unmarshal(data, &msg); err != nil {
			slog.Warn("unreadable event", "err", err)
			continue
		}
		msg.Item.Kind = msg.Type
		handle(msg.Item)
	}
}

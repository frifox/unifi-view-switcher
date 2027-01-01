package app

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"image"
	"image/color"
	"image/jpeg"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/coder/websocket"

	"github.com/frifox/unifi-view-switcher/internal/config"
	"github.com/frifox/unifi-view-switcher/internal/engine"
	"github.com/frifox/unifi-view-switcher/internal/protect"
)

// console is a fake Protect console that records every write.
type console struct {
	mu     sync.Mutex
	views  []protect.LiveView
	viewer string
	writes []string
	reads  map[string]int
	events chan string
}

func (c *console) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Header.Get("X-Api-Key") != "key" {
		w.WriteHeader(401)
		return
	}
	path := strings.TrimPrefix(r.URL.Path, "/proxy/protect/integration/v1/")
	if path == "subscribe/events" {
		conn, err := websocket.Accept(w, r, nil)
		if err != nil {
			return
		}
		defer conn.CloseNow()
		ctx := conn.CloseRead(r.Context())
		for {
			select {
			case <-ctx.Done():
				return
			case m := <-c.events:
				conn.Write(ctx, websocket.MessageText, []byte(m))
			}
		}
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	body, _ := io.ReadAll(r.Body)
	if r.Method == "GET" {
		if c.reads == nil {
			c.reads = map[string]int{}
		}
		c.reads[path]++
	}
	if r.Method != "GET" {
		c.writes = append(c.writes, r.Method+" "+path+" "+string(body))
	}
	if strings.HasSuffix(path, "/snapshot") {
		w.Header().Set("Content-Type", "image/jpeg")
		img := image.NewRGBA(image.Rect(0, 0, 160, 90))
		for x := range 160 {
			for y := range 90 {
				img.Set(x, y, color.RGBA{uint8(x), uint8(y * 2), 140, 255})
			}
		}
		jpeg.Encode(w, img, nil)
		return
	}
	var out any
	switch {
	case path == "cameras":
		out = []protect.Camera{{ID: "c1", Name: "Yard"}, {ID: "c2", Name: "Gate"}}
	case path == "users":
		out = []protect.User{{ID: "u1", Name: "someone"}}
	case path == "viewers":
		out = []protect.Viewer{{ID: "v1", Name: "TV", LiveView: &c.viewer}}
	case path == "liveviews" && r.Method == "GET":
		out = c.views
	case path == "liveviews":
		var v protect.LiveView
		json.Unmarshal(body, &v)
		v.ID = "lv" + string(rune('1'+len(c.views)))
		c.views = append(c.views, v)
		out = v
	case strings.HasPrefix(path, "viewers/"):
		var m map[string]string
		json.Unmarshal(body, &m)
		c.viewer = m["liveview"]
		out = m
	default:
		out = map[string]string{}
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	json.NewEncoder(w).Encode(out)
}

func (c *console) written() []string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return append([]string(nil), c.writes...)
}

func waitFor(t *testing.T, what string, ok func() bool) {
	t.Helper()
	for end := time.Now().Add(3 * time.Second); time.Now().Before(end); time.Sleep(10 * time.Millisecond) {
		if ok() {
			return
		}
	}
	t.Fatal("timed out waiting for " + what)
}

func testConfig(host, method string) (*config.Config, *config.Secrets) {
	return &config.Config{
		UniFi:  config.UniFi{Host: host},
		Switch: config.Switch{Method: method, Viewer: "TV", ViewName: "Viewport", Park: "yard", HoldSeconds: 0.3},
		Target: []config.Target{{Name: "yard", Cameras: []string{"Yard"}}, {Name: "gate", Cameras: []string{"Gate"}}},
		Rule: []config.Rule{
			{Name: "person", Target: "gate", Camera: "Gate", Types: []string{"person"}},
			{Name: "hook", Target: "gate", Webhook: "gate-open"},
		},
	}, &config.Secrets{APIKey: "key", WebhookToken: "tok"}
}

func run(t *testing.T, method string) (*console, *Triggers) {
	con := &console{events: make(chan string, 8)}
	srv := httptest.NewTLSServer(con)
	t.Cleanup(srv.Close)
	cfg, secrets := testConfig(strings.TrimPrefix(srv.URL, "https://"), method)
	sum := sha256.Sum256(srv.Certificate().Raw)
	client := protect.New(cfg.UniFi.Host, secrets.APIKey, hex.EncodeToString(sum[:]))
	ctx, cancel := context.WithCancel(context.Background())
	sw := NewSwitcher(client, cfg)
	eng := engine.New(sw, "yard", 0)
	tr := NewTriggers(cfg, secrets, sw, eng)
	var wg sync.WaitGroup
	wg.Add(2)
	go func() { defer wg.Done(); eng.Run(ctx) }()
	go func() {
		defer wg.Done()
		client.Subscribe(ctx, func(up bool) {
			tr.Connected.Store(up)
			if up {
				sw.RefreshCameras(ctx)
				eng.Resync()
			}
		}, tr.HandleEvent)
	}()
	t.Cleanup(func() { cancel(); wg.Wait() })
	waitFor(t, "connection", tr.Connected.Load)
	waitFor(t, "cameras", func() bool { _, ok := sw.CameraID("Gate"); return ok })
	waitFor(t, "viewer on a view", func() bool { con.mu.Lock(); defer con.mu.Unlock(); return con.viewer != "" })
	// Startup uses most of the request budget; let it recover so that the
	// short test hold is not spent waiting on the rate limit.
	time.Sleep(1200 * time.Millisecond)
	return con, tr
}

func event(kind, id string) string {
	b, _ := json.Marshal(map[string]any{"type": kind, "item": map[string]any{
		"id": id, "type": "smartDetectZone", "device": "c2",
		"start": time.Now().UnixMilli(), "smartDetectTypes": []string{"person"},
	}})
	return string(b)
}

func count(list []string, sub string) (n int) {
	for _, s := range list {
		if strings.Contains(s, sub) {
			n++
		}
	}
	return n
}

func TestEventSwitchesAndReturnsSlots(t *testing.T) {
	con, _ := run(t, config.MethodSlots)
	before := len(con.written())
	con.events <- event("add", "e1")
	con.events <- event("update", "e1") // same detection: no second trigger
	waitFor(t, "switch and return", func() bool { return len(con.written()) >= before+2 })
	time.Sleep(500 * time.Millisecond)
	w := con.written()[before:]
	if len(w) != 2 || !strings.Contains(w[0], "c2") || !strings.Contains(w[1], "c1") {
		t.Fatalf("writes: %v", w)
	}
}

func TestViewerMethod(t *testing.T) {
	con, _ := run(t, config.MethodViewer)
	con.events <- event("add", "e1")
	waitFor(t, "return", func() bool { return count(con.written(), "PATCH viewers/v1") >= 3 })
	if n := count(con.written(), "POST liveviews"); n != 2 {
		t.Fatalf("created %d views: %v", n, con.written())
	}
}

func TestPeriodicCheckRepairsWithoutNeedlessWrites(t *testing.T) {
	con := &console{}
	srv := httptest.NewTLSServer(con)
	defer srv.Close()
	cfg, _ := testConfig(strings.TrimPrefix(srv.URL, "https://"), config.MethodSlots)
	sw := NewSwitcher(protect.New(cfg.UniFi.Host, "key", ""), cfg)
	show := func() int {
		before := len(con.written())
		if err := sw.Show(context.Background(), "yard", true); err != nil {
			t.Fatal(err)
		}
		return len(con.written()) - before
	}
	show() // creates the view and assigns the viewer
	if n := show(); n != 0 {
		t.Fatalf("unchanged console: %d writes %v", n, con.written())
	}
	con.mu.Lock()
	con.viewer = "someone-elses-view"
	con.mu.Unlock()
	if n := show(); n != 1 || con.viewer != "lv1" {
		t.Fatalf("viewer not repaired: %d writes, on %q", n, con.viewer)
	}
}

func TestOldAddStillFiresAndStaleUpdateDoesNot(t *testing.T) {
	con, tr := run(t, config.MethodSlots)
	old := time.Now().Add(-time.Hour).UnixMilli()
	ev := protect.Event{Kind: "update", ID: "x", Type: "smartDetectZone", Device: "c2", Start: old, SmartDetectTypes: []string{"person"}}
	before := len(con.written())
	tr.HandleEvent(ev)
	time.Sleep(200 * time.Millisecond)
	if len(con.written()) != before {
		t.Fatal("stale update switched")
	}
	ev.Kind, ev.ID = "add", "y" // a skewed clock must not mute live events
	tr.HandleEvent(ev)
	waitFor(t, "switch", func() bool { return len(con.written()) > before })
}

func TestWebhook(t *testing.T) {
	con, tr := run(t, config.MethodSlots)
	h := tr.Handler()
	call := func(url, auth string) int {
		req := httptest.NewRequest("POST", url, nil)
		if auth != "" {
			req.Header.Set("Authorization", auth)
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec.Code
	}
	before := len(con.written())
	for _, c := range []struct {
		url, auth string
		code      int
	}{
		{"/event?trigger=gate-open", "", 401},
		{"/event?trigger=gate-open", "Bearer nope", 401},
		{"/event?trigger=gate-open&token=", "", 401},
		{"/event?trigger=other", "Bearer tok", 404},
		{"/event?trigger=gate-open", "Bearer tok", 204},
	} {
		if got := call(c.url, c.auth); got != c.code {
			t.Fatalf("%s %q: %d, want %d", c.url, c.auth, got, c.code)
		}
	}
	waitFor(t, "switch", func() bool { return len(con.written()) > before })
}

func TestDryRunNeverWrites(t *testing.T) {
	con := &console{}
	srv := httptest.NewTLSServer(con)
	defer srv.Close()
	cfg, _ := testConfig(strings.TrimPrefix(srv.URL, "https://"), config.MethodSlots)
	cfg.Switch.DryRun = true
	sw := NewSwitcher(protect.New(cfg.UniFi.Host, "key", ""), cfg)
	if err := sw.Show(context.Background(), "gate", true); err != nil {
		t.Fatal(err)
	}
	if w := con.written(); len(w) != 0 {
		t.Fatalf("writes: %v", w)
	}
}

func TestWrongFingerprintRejected(t *testing.T) {
	srv := httptest.NewTLSServer(&console{})
	defer srv.Close()
	c := protect.New(strings.TrimPrefix(srv.URL, "https://"), "key", strings.Repeat("0", 64))
	if _, err := c.Cameras(context.Background()); err == nil {
		t.Fatal("expected a certificate error")
	}
}

func TestExampleConfigLoads(t *testing.T) {
	dir := t.TempDir()
	secrets := filepath.Join(dir, "secrets.toml")
	os.WriteFile(secrets, []byte("api_key='a'\nwebhook_token='b'\n"), 0o600)
	if _, _, err := config.Load("../../deploy/config.example.toml", secrets); err != nil {
		t.Fatal(err)
	}
}

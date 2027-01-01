package app

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/frifox/unifi-view-switcher/internal/protect"
)

func startUI(t *testing.T) (*console, *Manager, string, func(method, path, body string, header ...string) (int, string)) {
	con := &console{events: make(chan string, 8)}
	srv := httptest.NewTLSServer(con)
	t.Cleanup(srv.Close)
	dir := t.TempDir()
	cp, sp := filepath.Join(dir, "config.toml"), filepath.Join(dir, "secrets.toml")
	hash, err := HashPassword("test-password")
	if err != nil {
		t.Fatal(err)
	}
	os.WriteFile(cp, []byte("[unifi]\nhost='"+strings.TrimPrefix(srv.URL, "https://")+"'\n[switch]\nviewer='TV'\npark='yard'\n[[target]]\nname='yard'\ncameras=['Yard']\n"), 0o600)
	os.WriteFile(sp, []byte("api_key='key'\nwebhook_token='test-token'\nui_password_hash='"+hash+"'\n"), 0o600)
	ctx, cancel := context.WithCancel(context.Background())
	m, err := NewManager(ctx, cp, sp)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { cancel(); m.Wait() })
	ui := httptest.NewServer(m.Handler())
	t.Cleanup(ui.Close)
	var token string // from the last sign-in
	return con, m, sp, func(method, path, body string, header ...string) (int, string) {
		req, _ := http.NewRequest(method, ui.URL+path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		for i := 0; i+1 < len(header); i += 2 {
			req.Header.Set(header[i], header[i+1])
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		b, _ := io.ReadAll(resp.Body)
		var signedIn struct{ Token string }
		if path == "/api/login" && json.Unmarshal(b, &signedIn) == nil && signedIn.Token != "" {
			token = signedIn.Token
		}
		return resp.StatusCode, string(b)
	}
}

func TestBrowsingDoesNotQueryTheConsole(t *testing.T) {
	con, _, _, call := startUI(t)
	call("POST", "/api/login", `{"password":"test-password"}`)
	count := func(path string) int {
		con.mu.Lock()
		defer con.mu.Unlock()
		return con.reads[path]
	}
	call("GET", "/api/cameras", "")
	call("GET", "/api/viewers", "")
	time.Sleep(300 * time.Millisecond) // startup requests finish
	cameras, viewers := count("cameras"), count("viewers")
	for range 10 {
		if code, out := call("GET", "/api/cameras", ""); code != 200 || !strings.Contains(out, "Gate") {
			t.Fatal(code, out)
		}
		call("GET", "/api/viewers", "")
	}
	if c, v := count("cameras"), count("viewers"); c != cameras || v != viewers {
		t.Fatalf("console queried again: cameras %d->%d, viewers %d->%d", cameras, c, viewers, v)
	}
}

func TestListsEveryLiveView(t *testing.T) {
	con, _, _, call := startUI(t)
	call("POST", "/api/login", `{"password":"test-password"}`)
	con.mu.Lock()
	con.views = append(con.views, protect.LiveView{ID: "old", Name: "Legacy", Owner: "u1",
		Slots: []protect.Slot{{Cameras: []string{"c1", "c2"}}, {Cameras: []string{"c1"}}}})
	con.mu.Unlock()
	code, out := call("GET", "/api/liveviews", "")
	if code != 200 || !strings.Contains(out, `"name":"Legacy","owner":"someone","ownerId":"u1","cameras":["c1","c2"]`) {
		t.Fatal(code, out)
	}
}

func TestLoginLimitAndBackups(t *testing.T) {
	_, _, secretsPath, call := startUI(t)
	// A backup owned by another user used to make every later save fail.
	if err := os.WriteFile(secretsPath+".bak", []byte("old"), 0o400); err != nil {
		t.Fatal(err)
	}
	if code, out := call("POST", "/api/login", `{"password":"test-password"}`); code != 200 {
		t.Fatal(code, out)
	}
	if code, out := call("PUT", "/api/secrets", `{"new_webhook_token":true}`); code != 200 {
		t.Fatal(code, out)
	}
	for range maxFailures {
		call("POST", "/api/login", `{"password":"nope"}`)
	}
	if code, _ := call("POST", "/api/login", `{"password":"test-password"}`); code != 429 {
		t.Fatal("expected 429, got", code)
	}
}

func TestUILoginConfigAndSecrets(t *testing.T) {
	_, m, secretsPath, call := startUI(t)
	expect := func(code int, method, path, body string, header ...string) string {
		t.Helper()
		got, out := call(method, path, body, header...)
		if got != code {
			t.Fatalf("%s %s: %d %s, want %d", method, path, got, out, code)
		}
		return out
	}
	expect(200, "GET", "/", "")
	for _, p := range []string{"/api/state", "/api/config", "/api/secrets", "/api/cameras"} {
		expect(401, "GET", p, "")
	}
	expect(401, "POST", "/api/login", `{"password":"nope"}`)
	expect(403, "POST", "/api/login", `{"password":"test-password"}`, "Origin", "http://evil.example")
	expect(415, "POST", "/api/login", `{"password":"test-password"}`, "Content-Type", "text/plain")
	expect(200, "POST", "/api/login", `{"password":"test-password"}`)

	if out := expect(200, "GET", "/api/secrets", ""); strings.Contains(out, `"key"`) || strings.Contains(out, "pbkdf2") {
		t.Fatalf("secrets leak: %s", out)
	}
	cfg := expect(200, "GET", "/api/config", "")
	if strings.Contains(cfg, "pbkdf2") {
		t.Fatal("hash in config")
	}
	changed := strings.Replace(cfg, `"hold_seconds":7`, `"hold_seconds":25`, 1)
	expect(200, "PUT", "/api/config", changed)
	expect(409, "PUT", "/api/config", changed) // stale revision
	if got := m.current.Load().cfg.Switch.HoldSeconds; got != 25 {
		t.Fatalf("hold %v", got)
	}
	fresh := expect(200, "GET", "/api/config", "")
	expect(400, "PUT", "/api/config", strings.Replace(fresh, `"park":"yard"`, `"park":"nothing"`, 1))
	// The stored key must not follow an edited address.
	host := m.current.Load().cfg.UniFi.Host
	expect(400, "PUT", "/api/config", strings.Replace(fresh, host, "evil.example", 1))
	expect(400, "PUT", "/api/secrets", `{"password":"test-password","host":"evil.example"}`)
	expect(400, "PUT", "/api/secrets", `{"password":"wrong","api_key":"x"}`)

	// The webhook survives the restarts, with its own authentication.
	expect(401, "GET", "/event?trigger=x", "")
	expect(404, "GET", "/event?trigger=x", "", "Authorization", "Bearer test-token")
	// The certificate pin needs the password.
	latest := expect(200, "GET", "/api/config", "")
	expect(400, "PUT", "/api/config", strings.Replace(latest, `"tls_fingerprint":""`, `"tls_fingerprint":"00"`, 1))
	expect(400, "PUT", "/api/secrets", `{"tls_fingerprint":"00"}`)
	// Token changes apply without rebuilding the engine.
	before := m.current.Load()
	expect(200, "PUT", "/api/secrets", `{"new_webhook_token":true}`)
	if m.current.Load() != before {
		t.Fatal("token change restarted the engine")
	}
	expect(401, "GET", "/event?trigger=x", "", "Authorization", "Bearer test-token")

	expect(200, "PUT", "/api/password", `{"current":"test-password","new":"another-password"}`)
	if b, _ := os.ReadFile(secretsPath); strings.Contains(string(b), "another-password") {
		t.Fatal("password stored in clear text")
	}
	expect(200, "GET", "/api/state", "")
	expect(401, "GET", "/api/state", "", "Authorization", "Bearer not.a.token")
	expect(401, "GET", "/api/state", "", "Authorization", "Bearer test-token")
	expect(200, "GET", "/api/cameras/c1/snapshot", "")
	expect(401, "GET", "/api/cameras/c1/snapshot", "", "Authorization", "")
	// The signing key is kept, so tokens survive a restart.
	if b, _ := os.ReadFile(secretsPath); !strings.Contains(string(b), "jwt_secret") {
		t.Fatal("signing key not saved")
	}
}

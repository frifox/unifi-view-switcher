package app

import (
	"context"
	"crypto/rand"
	"embed"
	"encoding/json"
	"errors"
	"io/fs"
	"net"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/frifox/unifi-view-switcher/internal/config"
	"github.com/frifox/unifi-view-switcher/internal/protect"
)

//go:embed web
var webFiles embed.FS

type snapshot struct {
	at   time.Time
	data []byte
}

type web struct {
	m *Manager

	mu sync.Mutex

	login    sync.Mutex             // one password check at a time, which also slows guessing
	failures map[string][]time.Time // recent wrong passwords by address, under mu

	viewerMu     sync.Mutex
	viewerList   []protect.Viewer
	viewerAt     time.Time
	viewerSource *protect.Client // the console viewerList came from

	viewMu     sync.Mutex
	viewList   []liveViewInfo
	viewAt     time.Time
	viewSource *protect.Client // the console viewList came from

	snapMu sync.Mutex
	snaps  map[string]snapshot
}

// Handler serves the UI, its API, and the webhook and health endpoints.
func (m *Manager) Handler() http.Handler {
	w := &web{m: m, snaps: map[string]snapshot{}, failures: map[string][]time.Time{}}
	mux := http.NewServeMux()
	delegate := func(rw http.ResponseWriter, r *http.Request) { m.current.Load().handler.ServeHTTP(rw, r) }
	for _, pattern := range []string{"GET /event", "POST /event", "GET /healthz", "GET /status"} {
		mux.HandleFunc(pattern, delegate)
	}

	static, _ := fs.Sub(webFiles, "web")
	mux.Handle("GET /", http.FileServerFS(static))

	mux.HandleFunc("GET /api/session", w.session)
	mux.HandleFunc("POST /api/login", w.doLogin)
	for pattern, h := range map[string]http.HandlerFunc{
		"GET /api/state":                 w.state,
		"GET /api/config":                w.getConfig,
		"PUT /api/config":                w.putConfig,
		"GET /api/cameras":               w.cameras,
		"GET /api/cameras/{id}/snapshot": w.snapshot,
		"GET /api/viewers":               w.viewers,
		"GET /api/liveviews":             w.liveViews,
		"POST /api/test":                 w.test,
		"GET /api/secrets":               w.getSecrets,
		"PUT /api/secrets":               w.putSecrets,
		"PUT /api/password":              w.password,
	} {
		mux.HandleFunc(pattern, w.authed(h))
	}

	return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		h := rw.Header()
		h.Set("Content-Security-Policy", "default-src 'self'; img-src 'self' blob:; frame-ancestors 'none'; base-uri 'none'; form-action 'self'")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("Cache-Control", "no-store")
		// Browser changes to the API must come from our own pages.
		if strings.HasPrefix(r.URL.Path, "/api/") && r.Method != http.MethodGet {
			if o := r.Header.Get("Origin"); o != "" {
				if u, err := url.Parse(o); err != nil || u.Host != r.Host {
					fail(rw, http.StatusForbidden, errors.New("cross-origin request refused"))
					return
				}
			}
			if r.Header.Get("Content-Type") != "application/json" {
				fail(rw, http.StatusUnsupportedMediaType, errors.New("JSON required"))
				return
			}
		}
		mux.ServeHTTP(rw, r)
	})
}

func reply(rw http.ResponseWriter, v any) {
	rw.Header().Set("Content-Type", "application/json")
	json.NewEncoder(rw).Encode(v)
}

func fail(rw http.ResponseWriter, code int, err error) {
	rw.Header().Set("Content-Type", "application/json")
	rw.WriteHeader(code)
	json.NewEncoder(rw).Encode(map[string]string{"error": err.Error()})
}

func read(rw http.ResponseWriter, r *http.Request, v any) bool {
	d := json.NewDecoder(http.MaxBytesReader(rw, r.Body, 256<<10))
	d.DisallowUnknownFields()
	if err := d.Decode(v); err != nil {
		fail(rw, http.StatusBadRequest, err)
		return false
	}
	return true
}

func (w *web) valid(r *http.Request) bool {
	token, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	return ok && validToken(w.m.current.Load().secrets().JWTSecret, token, time.Now())
}

func (w *web) authed(next http.HandlerFunc) http.HandlerFunc {
	return func(rw http.ResponseWriter, r *http.Request) {
		if !w.valid(r) {
			fail(rw, http.StatusUnauthorized, errors.New("sign in required"))
			return
		}
		next(rw, r)
	}
}

func (w *web) session(rw http.ResponseWriter, r *http.Request) {
	reply(rw, map[string]bool{
		"signedIn":    w.valid(r),
		"passwordSet": w.m.current.Load().secrets().UIPassword != "",
	})
}

const maxFailures = 5 // per address per minute

func address(r *http.Request) string {
	host, _, _ := net.SplitHostPort(r.RemoteAddr)
	return host
}

func (w *web) recentFailures(r *http.Request) []time.Time {
	f := w.failures[address(r)]
	for len(f) > 0 && time.Since(f[0]) > time.Minute {
		f = f[1:]
	}
	return f
}

// lockPassword takes the password-check lock unless this address has guessed
// wrong too often.
func (w *web) lockPassword(rw http.ResponseWriter, r *http.Request) bool {
	w.mu.Lock()
	n := len(w.recentFailures(r))
	w.mu.Unlock()
	if n >= maxFailures {
		fail(rw, http.StatusTooManyRequests, errors.New("too many wrong passwords; wait a minute"))
		return false
	}
	w.login.Lock()
	return true
}

func (w *web) check(r *http.Request, hash, password string) bool {
	if checkPassword(hash, password) {
		return true
	}
	w.mu.Lock()
	w.failures[address(r)] = append(w.recentFailures(r), time.Now())
	w.mu.Unlock()
	time.Sleep(time.Second)
	return false
}

func (w *web) doLogin(rw http.ResponseWriter, r *http.Request) {
	var in struct{ Password string }
	if !read(rw, r, &in) {
		return
	}
	if !w.lockPassword(rw, r) {
		return
	}
	defer w.login.Unlock()
	if !w.check(r, w.m.current.Load().secrets().UIPassword, in.Password) {
		fail(rw, http.StatusUnauthorized, errors.New("wrong password"))
		return
	}
	reply(rw, map[string]string{"token": newToken(w.m.current.Load().secrets().JWTSecret, time.Now())})
}

func (w *web) state(rw http.ResponseWriter, _ *http.Request) {
	r := w.m.current.Load()
	reply(rw, map[string]any{
		"eventStream": r.triggers.Connected.Load(),
		"dryRun":      r.cfg.Switch.DryRun,
		"engine":      r.eng.Status(),
		"log":         w.m.Log.Recent(),
		"revision":    w.m.revision.Load(),
	})
}

// configDoc is the editable part of the configuration.
type configDoc struct {
	Revision int64         `json:"revision"`
	Config   config.Config `json:"config"`
}

func (w *web) getConfig(rw http.ResponseWriter, _ *http.Request) {
	w.m.mu.Lock()
	defer w.m.mu.Unlock()
	reply(rw, configDoc{w.m.revision.Load(), *w.m.current.Load().cfg})
}

func (w *web) update(rw http.ResponseWriter, revision int64, change func(*config.Config, *config.Secrets) error) bool {
	err := w.m.Update(revision, change)
	switch {
	case errors.Is(err, ErrConflict):
		fail(rw, http.StatusConflict, err)
	case err != nil:
		fail(rw, http.StatusBadRequest, err)
	default:
		reply(rw, map[string]int64{"revision": w.m.revision.Load()})
		return true
	}
	return false
}

func (w *web) putConfig(rw http.ResponseWriter, r *http.Request) {
	var in configDoc
	if !read(rw, r, &in) {
		return
	}
	if in.Revision == 0 {
		fail(rw, http.StatusBadRequest, errors.New("revision required"))
		return
	}
	w.update(rw, in.Revision, func(c *config.Config, _ *config.Secrets) error {
		listen := c.Server.Listen // changing it here could lock the UI out
		// The API key must not be sent to another host by editing the address.
		if in.Config.UniFi.Host != c.UniFi.Host {
			return errors.New("change the console address together with its API key")
		}
		if in.Config.UniFi.TLSFingerprint != c.UniFi.TLSFingerprint {
			return errors.New("changing the certificate fingerprint needs the password")
		}
		*c = in.Config
		c.Server.Listen = listen
		return nil
	})
}

func (w *web) cameras(rw http.ResponseWriter, r *http.Request) {
	// The switching logic keeps this list fresh, so browsing costs the
	// console nothing. Its request limit is small.
	rt := w.m.current.Load()
	cams := rt.sw.Cameras()
	if len(cams) == 0 {
		ctx, cancel := context.WithTimeout(r.Context(), 8*time.Second)
		defer cancel()
		if err := rt.sw.RefreshCameras(ctx); err != nil {
			fail(rw, http.StatusBadGateway, err)
			return
		}
		cams = rt.sw.Cameras()
	}
	out := []map[string]any{}
	for _, c := range cams {
		out = append(out, map[string]any{"id": c.ID, "name": c.Name, "state": c.State, "types": c.Flags.SmartDetectTypes})
	}
	reply(rw, out)
}

// liveViewInfo describes one live view on the console, whoever made it.
type liveViewInfo struct {
	ID      string   `json:"id"`
	Name    string   `json:"name"`
	Owner   string   `json:"owner,omitempty"`
	OwnerID string   `json:"ownerId"`
	Cameras []string `json:"cameras"` // IDs, in slot order
	Viewers []string `json:"viewers"` // names of the viewers showing it
}

func listLiveViews(ctx context.Context, client *protect.Client) ([]liveViewInfo, error) {
	views, err := client.LiveViews(ctx)
	if err != nil {
		return nil, err
	}
	viewers, err := client.Viewers(ctx)
	if err != nil {
		return nil, err
	}
	// Owner names are a nicety: the list is still useful without them.
	names := map[string]string{}
	if users, err := client.Users(ctx); err == nil {
		for _, u := range users {
			names[u.ID] = u.Name
		}
	}
	out := []liveViewInfo{}
	for _, v := range views {
		info := liveViewInfo{ID: v.ID, Name: v.Name, Owner: names[v.Owner], OwnerID: v.Owner, Cameras: []string{}, Viewers: []string{}}
		for _, s := range v.Slots {
			for _, c := range s.Cameras {
				if !slices.Contains(info.Cameras, c) {
					info.Cameras = append(info.Cameras, c)
				}
			}
		}
		for _, x := range viewers {
			if x.LiveView != nil && *x.LiveView == v.ID {
				info.Viewers = append(info.Viewers, x.Name)
			}
		}
		out = append(out, info)
	}
	return out, nil
}

// liveViews is cached, to spare the console's small request limit.
func (w *web) liveViews(rw http.ResponseWriter, r *http.Request) {
	client := w.m.current.Load().client
	w.viewMu.Lock()
	defer w.viewMu.Unlock()
	if w.viewSource != client || time.Since(w.viewAt) > 30*time.Second {
		ctx, cancel := context.WithTimeout(r.Context(), 8*time.Second)
		defer cancel()
		list, err := listLiveViews(ctx, client)
		switch {
		case err == nil:
			w.viewList, w.viewAt, w.viewSource = list, time.Now(), client
		case w.viewSource != client: // nothing older to fall back on
			fail(rw, http.StatusBadGateway, err)
			return
		}
	}
	reply(rw, w.viewList)
}

func (w *web) snapshot(rw http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	rt := w.m.current.Load()
	if rt.sw.CameraName(id) == id {
		fail(rw, http.StatusNotFound, errors.New("unknown camera"))
		return
	}
	w.snapMu.Lock()
	s := w.snaps[id]
	w.snapMu.Unlock()
	if time.Since(s.at) > 10*time.Second {
		ctx, cancel := context.WithTimeout(r.Context(), 8*time.Second)
		defer cancel()
		data, err := rt.client.Snapshot(ctx, id)
		if err != nil {
			fail(rw, http.StatusBadGateway, err)
			return
		}
		s = snapshot{time.Now(), data}
		w.snapMu.Lock()
		w.snaps[id] = s
		w.snapMu.Unlock()
	}
	rw.Header().Set("Content-Type", "image/jpeg")
	rw.Write(s.data)
}

func (w *web) viewers(rw http.ResponseWriter, r *http.Request) {
	client := w.m.current.Load().client
	w.viewerMu.Lock()
	defer w.viewerMu.Unlock()
	if w.viewerSource != client || time.Since(w.viewerAt) > time.Minute {
		ctx, cancel := context.WithTimeout(r.Context(), 8*time.Second)
		defer cancel()
		vs, err := client.Viewers(ctx)
		switch {
		case err == nil:
			w.viewerList, w.viewerAt, w.viewerSource = vs, time.Now(), client
		case w.viewerSource != client: // nothing older to fall back on
			fail(rw, http.StatusBadGateway, err)
			return
		}
	}
	reply(rw, w.viewerList)
}

// test shows a target for its hold time, as a trigger would.
func (w *web) test(rw http.ResponseWriter, r *http.Request) {
	var in struct{ Target string }
	if !read(rw, r, &in) {
		return
	}
	rt := w.m.current.Load()
	if _, ok := rt.cfg.FindTarget(in.Target); !ok {
		fail(rw, http.StatusNotFound, errors.New("unknown view"))
		return
	}
	if !rt.triggers.fire(config.Rule{Name: "test from UI", Target: in.Target, Priority: 1 << 20}, "ui", time.Now()) {
		fail(rw, http.StatusServiceUnavailable, errors.New("restarting, try again"))
		return
	}
	reply(rw, true)
}

func (w *web) getSecrets(rw http.ResponseWriter, _ *http.Request) {
	s := w.m.current.Load().secrets()
	// The API key is write-only. The webhook tokens must be readable, to be
	// copied into Protect or the sender.
	reply(rw, map[string]any{"webhook_token": s.WebhookToken, "url_token": s.URLToken, "has_api_key": s.APIKey != ""})
}

func (w *web) putSecrets(rw http.ResponseWriter, r *http.Request) {
	var in struct {
		Password        string  `json:"password"`
		Host            string  `json:"host"`
		APIKey          string  `json:"api_key"`
		TLSFingerprint  *string `json:"tls_fingerprint"` // nil: unchanged
		NewWebhookToken bool    `json:"new_webhook_token"`
		NewURLToken     bool    `json:"new_url_token"`
	}
	if !read(rw, r, &in) {
		return
	}
	if !w.lockPassword(rw, r) {
		return
	}
	defer w.login.Unlock()
	w.update(rw, 0, func(c *config.Config, s *config.Secrets) error {
		newPin := in.TLSFingerprint != nil && *in.TLSFingerprint != c.UniFi.TLSFingerprint
		if in.Host != "" && in.Host != c.UniFi.Host || in.APIKey != "" || newPin {
			if !w.check(r, s.UIPassword, in.Password) {
				return errors.New("wrong password")
			}
			if in.Host != "" && in.Host != c.UniFi.Host {
				if in.APIKey == "" {
					return errors.New("a new console address needs its API key")
				}
				if strings.ContainsAny(in.Host, "/?#@ ") {
					return errors.New("the address must be a host name or IP")
				}
				c.UniFi.Host = in.Host
				c.UniFi.TLSFingerprint = "" // the old pin belongs to the old host
			}
			if in.TLSFingerprint != nil {
				c.UniFi.TLSFingerprint = *in.TLSFingerprint
			}
			if in.APIKey != "" {
				s.APIKey = in.APIKey
			}
		}
		if in.NewWebhookToken {
			s.WebhookToken = rand.Text()
		}
		if in.NewURLToken {
			s.URLToken = rand.Text()
		}
		return nil
	})
}

func (w *web) password(rw http.ResponseWriter, r *http.Request) {
	var in struct{ Current, New string }
	if !read(rw, r, &in) {
		return
	}
	if !w.lockPassword(rw, r) {
		return
	}
	defer w.login.Unlock()
	hash, err := HashPassword(in.New)
	if err != nil {
		fail(rw, http.StatusBadRequest, err)
		return
	}
	err = w.m.Update(0, func(_ *config.Config, s *config.Secrets) error {
		if !w.check(r, s.UIPassword, in.Current) {
			return errors.New("wrong current password")
		}
		s.UIPassword = hash
		return nil
	})
	if err != nil {
		fail(rw, http.StatusBadRequest, err)
		return
	}
	reply(rw, true)
}

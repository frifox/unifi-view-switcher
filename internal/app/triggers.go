package app

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/frifox/unifi-view-switcher/internal/config"
	"github.com/frifox/unifi-view-switcher/internal/engine"
	"github.com/frifox/unifi-view-switcher/internal/protect"
)

// An update for an event we never saw begin, older than this, is history.
const maxEventAge = time.Minute

// Triggers turns Protect events and webhooks into engine triggers.
type Triggers struct {
	cfg       *config.Config
	secrets   atomic.Pointer[config.Secrets] // replaced without a restart
	sw        *Switcher
	eng       *engine.Engine
	Connected atomic.Bool
	Log       *EventLog // may be nil

	mu        sync.Mutex
	fired     map[string]time.Time // event ID + rule name, and event ID alone
	refreshed time.Time            // last refresh caused by an unknown camera
}

func NewTriggers(cfg *config.Config, secrets *config.Secrets, sw *Switcher, eng *engine.Engine) *Triggers {
	tr := &Triggers{cfg: cfg, sw: sw, eng: eng, fired: map[string]time.Time{}}
	tr.secrets.Store(secrets)
	return tr
}

func (tr *Triggers) fire(r config.Rule, source string, received time.Time) bool {
	hold := r.HoldSeconds
	if hold == 0 {
		hold = tr.cfg.Switch.HoldSeconds
	}
	return tr.eng.Fire(engine.Trigger{
		Rule: r.Name, Source: source, Target: r.Target,
		Priority: rank(tr.cfg.Rule, r), Hold: config.Seconds(hold), Received: received,
	})
}

// rank gives earlier rules the higher priority. A rule that is not in the list
// (a test from the UI) keeps the priority it came with.
func rank(rules []config.Rule, r config.Rule) int {
	i := slices.IndexFunc(rules, func(x config.Rule) bool { return x.Name == r.Name })
	if i < 0 {
		return r.Priority
	}
	return len(rules) - i
}

// once reports whether this event has not yet fired this rule.
func (tr *Triggers) once(key string, now time.Time) bool {
	tr.mu.Lock()
	defer tr.mu.Unlock()
	for k, at := range tr.fired {
		if now.Sub(at) > time.Hour {
			delete(tr.fired, k)
		}
	}
	if _, ok := tr.fired[key]; ok {
		return false
	}
	tr.fired[key] = now
	return true
}

func (tr *Triggers) seen(key string) bool {
	tr.mu.Lock()
	defer tr.mu.Unlock()
	_, ok := tr.fired[key]
	return ok
}

// refreshUnknown reloads cameras when an event names one we do not know,
// at most every 30 seconds.
func (tr *Triggers) refreshUnknown(id string, now time.Time) {
	if _, ok := tr.sw.CameraID(id); ok || now.Sub(tr.refreshed) < 30*time.Second {
		return
	}
	tr.refreshed = now // only the event stream goroutine gets here
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if err := tr.sw.RefreshCameras(ctx); err != nil {
		slog.Warn("camera refresh failed", "err", err)
	}
}

// HandleEvent processes one message from the Protect event stream.
func (tr *Triggers) HandleEvent(ev protect.Event) {
	now := time.Now()
	age := now.Sub(time.UnixMilli(ev.Start))
	// Logged for every message so that stream and webhook timing can be compared.
	slog.Info("protect event", "kind", ev.Kind, "type", ev.Type, "types", ev.SmartDetectTypes,
		"camera", ev.Device, "id", ev.ID, "start", ev.Start, "age_ms", age.Milliseconds(), "ended", ev.End != nil)
	// "add" is always live, whatever the clocks say: the stream replays nothing.
	if ev.Kind == "add" {
		tr.once(ev.ID, now)
	} else if ev.End != nil || (!tr.seen(ev.ID) && age > maxEventAge) {
		return
	}
	tr.refreshUnknown(ev.Device, now)
	var fired []string
	defer func() { tr.Log.Detection(ev, tr.sw.CameraName(ev.Device), fired) }()
	for _, r := range tr.cfg.Rule {
		if r.Disabled || r.Camera == "" {
			continue
		}
		if id, ok := tr.sw.CameraID(r.Camera); !ok || id != ev.Device {
			continue
		}
		// "motion" and "ring" match the event type; the rest match detected objects.
		match := slices.ContainsFunc(r.Types, func(t string) bool {
			return t == ev.Type || slices.Contains(ev.SmartDetectTypes, t)
		})
		if match && tr.once(ev.ID+"/"+r.Name, now) {
			tr.fire(r, "protect", now)
			fired = append(fired, r.Name)
		}
	}
}

func equal(a, b string) bool {
	return b != "" && subtle.ConstantTimeCompare([]byte(a), []byte(b)) == 1
}

func (tr *Triggers) bearer(req *http.Request) bool {
	token, ok := strings.CutPrefix(req.Header.Get("Authorization"), "Bearer ")
	return ok && equal(token, tr.secrets.Load().WebhookToken)
}

// serveEvent handles GET and POST /event?trigger=name.
func (tr *Triggers) serveEvent(w http.ResponseWriter, req *http.Request) {
	now := time.Now()
	name := req.URL.Query().Get("trigger")
	authed := tr.bearer(req)
	urlToken := !authed && equal(req.URL.Query().Get("token"), tr.secrets.Load().URLToken)
	if !authed && !urlToken {
		slog.Warn("webhook rejected: bad or missing token", "from", req.RemoteAddr)
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	body, _ := io.ReadAll(http.MaxBytesReader(w, req.Body, 4<<10))
	slog.Info("webhook", "trigger", name, "method", req.Method, "from", req.RemoteAddr, "body", string(body))

	var matched []config.Rule
	for _, r := range tr.cfg.Rule {
		if !r.Disabled && r.Webhook != "" && r.Webhook == name && (authed || r.URLToken) {
			matched = append(matched, r)
		}
	}
	names := make([]string, len(matched))
	for i, r := range matched {
		names[i] = r.Name
	}
	tr.Log.Add(Entry{Kind: "webhook", Trigger: name, Rules: names})
	if len(matched) == 0 {
		http.Error(w, "no rule for this trigger", http.StatusNotFound)
		return
	}
	for _, r := range matched {
		if !tr.fire(r, "webhook", now) {
			http.Error(w, "restarting, try again", http.StatusServiceUnavailable)
			return
		}
	}
	w.WriteHeader(http.StatusNoContent)
}

// Handler serves the webhook, health and status endpoints.
func (tr *Triggers) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /event", tr.serveEvent)
	mux.HandleFunc("POST /event", tr.serveEvent)
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		if !tr.Connected.Load() {
			http.Error(w, "event stream disconnected", http.StatusServiceUnavailable)
			return
		}
		io.WriteString(w, "ok\n")
	})
	mux.HandleFunc("GET /status", func(w http.ResponseWriter, req *http.Request) {
		if !tr.bearer(req) {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{
			"eventStream": tr.Connected.Load(),
			"dryRun":      tr.cfg.Switch.DryRun,
			"engine":      tr.eng.Status(),
		})
	})
	return mux
}

package app

import (
	"context"
	"crypto/rand"
	"errors"
	"log/slog"
	"net/http"
	"reflect"
	"sync"
	"sync/atomic"
	"time"

	"github.com/frifox/unifi-view-switcher/internal/config"
	"github.com/frifox/unifi-view-switcher/internal/engine"
	"github.com/frifox/unifi-view-switcher/internal/protect"
)

// runtime is everything built from one version of the configuration.
type runtime struct {
	cfg      *config.Config
	client   *protect.Client
	sw       *Switcher
	eng      *engine.Engine
	triggers *Triggers
	handler  http.Handler
	cancel   context.CancelFunc
	done     sync.WaitGroup
}

// Manager owns the configuration files and replaces the runtime when they change.
type Manager struct {
	configPath, secretsPath string
	Log                     *EventLog

	mu       sync.Mutex // serialises changes
	ctx      context.Context
	current  atomic.Pointer[runtime]
	revision atomic.Int64
}

// ErrConflict means the configuration changed since the editor loaded it.
var ErrConflict = errors.New("the configuration was changed elsewhere; reload and try again")

func NewManager(ctx context.Context, configPath, secretsPath string) (*Manager, error) {
	cfg, secrets, err := config.Load(configPath, secretsPath)
	if err != nil {
		return nil, err
	}
	if secrets.JWTSecret == "" {
		secrets.JWTSecret = rand.Text()
		// Unsaved, sign-ins would only last until the next restart.
		if err := config.Save(secretsPath, secrets); err != nil {
			slog.Warn("could not save the token signing key", "err", err)
		}
	}
	m := &Manager{configPath: configPath, secretsPath: secretsPath, Log: &EventLog{}, ctx: ctx}
	m.revision.Store(time.Now().Unix())
	m.start(cfg, secrets, nil)
	return m, nil
}

// logged records switches, but not the periodic re-checks.
type logged struct {
	sw  *Switcher
	log *EventLog

	mu   sync.Mutex
	last string // last error, so that retries do not flood the log
}

func (l *logged) Show(ctx context.Context, target string, verify bool) error {
	err := l.sw.Show(ctx, target, verify)
	l.mu.Lock()
	defer l.mu.Unlock()
	switch {
	case err != nil && !errors.Is(err, context.Canceled):
		if err.Error() != l.last {
			l.log.Add(Entry{Kind: "error", Target: target, Message: err.Error()})
		}
		l.last = err.Error()
	case err == nil:
		l.last = ""
		if !verify {
			l.log.Add(Entry{Kind: "switch", Target: target})
		}
	}
	return err
}

func (m *Manager) start(cfg *config.Config, secrets *config.Secrets, old *runtime) {
	var client *protect.Client
	// Keeping the client keeps its connection and its view of the rate limit.
	if old != nil && old.cfg.UniFi == cfg.UniFi && old.secrets().APIKey == secrets.APIKey {
		client = old.client
	} else {
		client = protect.New(cfg.UniFi.Host, secrets.APIKey, cfg.UniFi.TLSFingerprint)
	}
	ctx, cancel := context.WithCancel(m.ctx)
	r := &runtime{cfg: cfg, client: client, cancel: cancel}
	r.sw = NewSwitcher(client, cfg)
	if old != nil && client == old.client {
		r.sw.cameras = old.sw.Cameras() // same console, so still valid
	}
	r.eng = engine.New(&logged{sw: r.sw, log: m.Log}, cfg.Switch.Park, config.Seconds(cfg.Switch.PriorityWindow))
	r.triggers = NewTriggers(cfg, secrets, r.sw, r.eng)
	r.triggers.Log = m.Log
	r.handler = r.triggers.Handler()

	r.done.Add(3)
	go func() { defer r.done.Done(); r.eng.Run(ctx) }()
	// The console may be down; the stream and the engine both retry.
	go func() {
		defer r.done.Done()
		client.Subscribe(ctx, func(up bool) {
			r.triggers.Connected.Store(up)
			if up {
				slog.Info("event stream connected")
				r.eng.Resync() // also reloads the cameras
			}
		}, r.triggers.HandleEvent)
	}()
	// Catches changes made behind our back: another view picked on the
	// Viewport, a deleted live view, a re-adopted camera.
	go func() {
		defer r.done.Done()
		t := time.NewTicker(30 * time.Second)
		defer t.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-t.C:
				r.eng.Resync()
			}
		}
	}()
	m.current.Store(r)
}

// Update changes the configuration and secrets together. change works on copies;
// nothing is saved or restarted unless the result is valid. A non-zero revision
// must match the current one.
func (m *Manager) Update(revision int64, change func(*config.Config, *config.Secrets) error) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	old := m.current.Load()
	if revision != 0 && revision != m.revision.Load() {
		return ErrConflict
	}
	cfg, secrets := *old.cfg, *old.secrets()
	if err := change(&cfg, &secrets); err != nil {
		return err
	}
	if err := cfg.Validate(); err != nil {
		return err
	}
	if err := config.CheckSecrets(&cfg, &secrets); err != nil {
		return err
	}
	// Only changed files are written, and a failure leaves neither changed:
	// a new API key must never be stored next to an old console address.
	secretsChanged := secrets != *old.secrets()
	configChanged := !reflect.DeepEqual(&cfg, old.cfg)
	if secretsChanged {
		if err := config.Save(m.secretsPath, &secrets); err != nil {
			return err
		}
	}
	if configChanged {
		if err := config.Save(m.configPath, &cfg); err != nil {
			if secretsChanged {
				err = errors.Join(err, config.Save(m.secretsPath, old.secrets()))
			}
			return err
		}
	}

	// Passwords and tokens apply without disturbing the screen.
	if !configChanged && secrets.APIKey == old.secrets().APIKey {
		old.triggers.secrets.Store(&secrets)
		return nil
	}
	// The new engine takes over the screen, unless it cannot restore what the
	// old one changed; then the old one parks its view on the way out.
	lettingGo := (cfg.Switch.DryRun && !old.cfg.Switch.DryRun) ||
		cfg.Switch.Viewer != old.cfg.Switch.Viewer || cfg.UniFi.Host != old.cfg.UniFi.Host
	if !lettingGo {
		old.eng.Detach()
	}
	old.cancel()
	old.done.Wait()
	m.start(&cfg, &secrets, old)
	m.revision.Add(1)
	slog.Info("configuration updated")
	return nil
}

func (r *runtime) secrets() *config.Secrets { return r.triggers.secrets.Load() }

// Wait blocks until the runtime has stopped after the context ended.
func (m *Manager) Wait() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.current.Load().done.Wait()
}

// Package app connects the configuration, Protect, the engine and HTTP.
package app

import (
	"context"
	"fmt"
	"log/slog"
	"reflect"
	"slices"
	"sync"

	"github.com/frifox/unifi-view-switcher/internal/config"
	"github.com/frifox/unifi-view-switcher/internal/protect"
)

// API is the part of the Protect client the app uses.
type API interface {
	Cameras(context.Context) ([]protect.Camera, error)
	Viewers(context.Context) ([]protect.Viewer, error)
	LiveViews(context.Context) ([]protect.LiveView, error)
	CreateLiveView(context.Context, protect.LiveViewBody) (protect.LiveView, error)
	PatchLiveView(context.Context, string, protect.LiveViewBody) error
	SetViewerLiveView(context.Context, string, string) error
}

// Switcher implements engine.Switcher for both switching methods. IDs are
// cached so that a normal switch costs exactly one request.
type Switcher struct {
	api API
	cfg *config.Config

	mu      sync.Mutex
	cameras []protect.Camera
	views   map[string]protect.LiveView // by name
	viewer  *protect.Viewer
}

func NewSwitcher(api API, cfg *config.Config) *Switcher {
	return &Switcher{api: api, cfg: cfg, views: map[string]protect.LiveView{}}
}

// RefreshCameras reloads the camera list.
func (s *Switcher) RefreshCameras(ctx context.Context) error {
	cams, err := s.api.Cameras(ctx)
	if err != nil {
		return err
	}
	if len(cams) == 0 {
		return fmt.Errorf("console returned no cameras") // keep what we know
	}
	s.mu.Lock()
	s.cameras = cams
	s.mu.Unlock()
	return nil
}

// Cameras returns the cached list.
func (s *Switcher) Cameras() []protect.Camera {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.cameras)
}

// CameraID resolves a configured name or ID from the cache.
func (s *Switcher) CameraID(ref string) (string, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, c := range s.cameras {
		if c.ID == ref || c.Name == ref {
			return c.ID, true
		}
	}
	return "", false
}

// CameraName returns the cached name, or the ID if unknown.
func (s *Switcher) CameraName(id string) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, c := range s.cameras {
		if c.ID == id {
			return c.Name
		}
	}
	return id
}

func (s *Switcher) slots(ctx context.Context, t config.Target, verify bool) ([]protect.Slot, error) {
	if verify {
		// A re-adopted camera keeps its name but gets a new ID.
		if err := s.RefreshCameras(ctx); err != nil {
			return nil, err
		}
	}
	var out []protect.Slot
	for _, ref := range t.Cameras {
		id, ok := s.CameraID(ref)
		if !ok {
			if err := s.RefreshCameras(ctx); err != nil {
				return nil, err
			}
			if id, ok = s.CameraID(ref); !ok {
				return nil, fmt.Errorf("camera %q not found", ref)
			}
		}
		out = append(out, protect.Slot{Cameras: []string{id}, CycleMode: "motion", CycleInterval: 0})
	}
	return out, nil
}

// view returns the live view with this name, creating it with body if missing.
func (s *Switcher) view(ctx context.Context, body protect.LiveViewBody, verify bool) (protect.LiveView, bool, error) {
	if v, ok := s.views[body.Name]; ok && !verify {
		return v, false, nil
	}
	all, err := s.api.LiveViews(ctx)
	if err != nil {
		return protect.LiveView{}, false, err
	}
	for _, v := range all {
		if v.Name == body.Name {
			s.views[v.Name] = v
			return v, false, nil
		}
	}
	v, err := s.api.CreateLiveView(ctx, body)
	if err != nil {
		return v, false, err
	}
	slog.Info("created live view", "name", body.Name)
	s.views[body.Name] = v
	return v, true, nil
}

func (s *Switcher) findViewer(ctx context.Context, verify bool) (*protect.Viewer, error) {
	if s.viewer != nil && !verify {
		return s.viewer, nil
	}
	all, err := s.api.Viewers(ctx)
	if err != nil {
		return nil, err
	}
	for _, v := range all {
		if v.ID == s.cfg.Switch.Viewer || v.Name == s.cfg.Switch.Viewer {
			s.viewer = &v
			return s.viewer, nil
		}
	}
	return nil, fmt.Errorf("viewer %q not found", s.cfg.Switch.Viewer)
}

func (s *Switcher) assign(ctx context.Context, viewID string) error {
	if err := s.api.SetViewerLiveView(ctx, s.viewer.ID, viewID); err != nil {
		return err
	}
	s.viewer.LiveView = &viewID
	return nil
}

// Show is called by one engine goroutine at a time.
func (s *Switcher) Show(ctx context.Context, target string, verify bool) error {
	t, ok := s.cfg.FindTarget(target)
	if !ok {
		return fmt.Errorf("unknown target %q", target)
	}
	slots, err := s.slots(ctx, t, verify)
	if err != nil {
		return err
	}
	if s.cfg.Switch.DryRun {
		level := slog.LevelInfo
		if verify {
			level = slog.LevelDebug // the periodic re-check would flood the log
		}
		slog.Log(ctx, level, "dry run: would show", "target", t.Name, "cameras", t.Cameras)
		return nil
	}
	body := protect.LiveViewBody{Name: s.cfg.Switch.ViewName, IsGlobal: true, Layout: len(slots), Slots: slots}

	// Without verify, cached IDs are trusted so that a switch is one request.
	// With verify, state is read back and only differences are written, so a
	// periodic check does not disturb the picture.
	if s.cfg.Switch.Method == config.MethodViewer {
		body.Name = s.cfg.Switch.ViewName + ": " + t.Name
		v, _, err := s.view(ctx, body, verify)
		if err != nil {
			return err
		}
		if !sameContent(v, body) {
			if err := s.api.PatchLiveView(ctx, v.ID, body); err != nil {
				delete(s.views, body.Name)
				return err
			}
			v.Layout, v.Slots = body.Layout, body.Slots
			s.views[body.Name] = v
		}
		viewer, err := s.findViewer(ctx, verify)
		if err != nil {
			return err
		}
		if verify && viewer.LiveView != nil && *viewer.LiveView == v.ID {
			return nil
		}
		if err := s.assign(ctx, v.ID); err != nil {
			delete(s.views, body.Name)
			return err
		}
		return nil
	}

	v, created, err := s.view(ctx, body, verify)
	if err != nil {
		return err
	}
	if !created && (!verify || !sameContent(v, body)) {
		body.IsGlobal = v.IsGlobal
		if err := s.api.PatchLiveView(ctx, v.ID, body); err != nil {
			delete(s.views, body.Name)
			return err
		}
		v.Layout, v.Slots = body.Layout, body.Slots
		s.views[body.Name] = v
	}
	if (verify || created) && s.cfg.Switch.Viewer != "" {
		viewer, err := s.findViewer(ctx, true)
		if err != nil {
			return err
		}
		if viewer.LiveView == nil || *viewer.LiveView != v.ID {
			return s.assign(ctx, v.ID)
		}
	}
	return nil
}

func sameContent(v protect.LiveView, b protect.LiveViewBody) bool {
	if v.Layout != b.Layout || len(v.Slots) != len(b.Slots) {
		return false
	}
	for i := range v.Slots {
		if !reflect.DeepEqual(v.Slots[i].Cameras, b.Slots[i].Cameras) {
			return false
		}
	}
	return true
}

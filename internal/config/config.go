// Package config loads and validates the application configuration.
package config

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"syscall"
	"time"

	"github.com/BurntSushi/toml"
)

const (
	MethodSlots  = "slots"  // rewrite the cameras of one live view
	MethodViewer = "viewer" // point the viewer at a prepared live view per target
)

type Config struct {
	UniFi  UniFi    `toml:"unifi" json:"unifi"`
	Server Server   `toml:"server" json:"server"`
	Switch Switch   `toml:"switch" json:"switch"`
	Target []Target `toml:"target" json:"target"`
	Rule   []Rule   `toml:"rule" json:"rule"`
}

type UniFi struct {
	Host string `toml:"host" json:"host"`
	// SHA-256 of the console certificate (hex). Empty disables verification.
	TLSFingerprint string `toml:"tls_fingerprint" json:"tls_fingerprint"`
}

type Server struct {
	Listen string `toml:"listen" json:"listen"`
}

type Switch struct {
	Method         string  `toml:"method" json:"method"`
	Viewer         string  `toml:"viewer" json:"viewer"` // viewer name or ID
	ViewName       string  `toml:"view_name" json:"view_name"`
	Park           string  `toml:"park" json:"park"` // target name
	HoldSeconds    float64 `toml:"hold_seconds" json:"hold_seconds"`
	PriorityWindow float64 `toml:"priority_window_seconds" json:"priority_window_seconds"`
	DryRun         bool    `toml:"dry_run" json:"dry_run"`
}

type Target struct {
	Name    string   `toml:"name" json:"name"`
	Cameras []string `toml:"cameras" json:"cameras"` // camera names or IDs
}

// Rule matches either Protect events (Camera + Types) or a webhook name.
type Rule struct {
	Name     string   `toml:"name" json:"name"`
	Target   string   `toml:"target" json:"target"`
	Camera   string   `toml:"camera" json:"camera"`
	Types    []string `toml:"types" json:"types"`
	Webhook  string   `toml:"webhook" json:"webhook"`
	URLToken bool     `toml:"url_token" json:"url_token"` // webhook may authenticate with ?token=
	// Deprecated: the order of the rules sets their priority. Still read so
	// that older files load.
	Priority    int     `toml:"priority,omitempty" json:"priority,omitempty"`
	HoldSeconds float64 `toml:"hold_seconds" json:"hold_seconds"`
	Disabled    bool    `toml:"disabled" json:"disabled"`
}

type Secrets struct {
	APIKey       string `toml:"api_key" json:"api_key"`
	WebhookToken string `toml:"webhook_token" json:"webhook_token"`
	URLToken     string `toml:"url_token" json:"url_token"`
	UIPassword   string `toml:"ui_password_hash" json:"-"`
	JWTSecret    string `toml:"jwt_secret" json:"-"` // signs UI sign-in tokens
}

func Seconds(s float64) time.Duration { return time.Duration(s * float64(time.Second)) }

// Load reads both files and rejects unknown keys, so typos do not pass silently.
func Load(configPath, secretsPath string) (*Config, *Secrets, error) {
	c := &Config{
		Server: Server{Listen: ":80"},
		Switch: Switch{Method: MethodSlots, ViewName: "Viewport", HoldSeconds: 7, PriorityWindow: 2},
	}
	s := &Secrets{}
	for path, dst := range map[string]any{configPath: c, secretsPath: s} {
		md, err := toml.DecodeFile(path, dst)
		if err != nil {
			return nil, nil, fmt.Errorf("%s: %w", path, err)
		}
		if u := md.Undecoded(); len(u) > 0 {
			return nil, nil, fmt.Errorf("%s: unknown keys %v", path, u)
		}
	}
	if err := c.Validate(); err != nil {
		return nil, nil, err
	}
	if err := CheckSecrets(c, s); err != nil {
		return nil, nil, err
	}
	return c, s, nil
}

// CheckSecrets validates the rules that depend on both files.
func CheckSecrets(c *Config, s *Secrets) error {
	if s.APIKey == "" || s.WebhookToken == "" {
		return errors.New("secrets: api_key and webhook_token are required")
	}
	for _, r := range c.Rule {
		if r.URLToken && s.URLToken == "" {
			return fmt.Errorf("rule %q uses url_token but secrets has none", r.Name)
		}
		if r.URLToken && s.URLToken == s.WebhookToken {
			return errors.New("secrets: url_token must differ from webhook_token")
		}
	}
	return nil
}

// Save replaces a file atomically, keeping its owner and mode and the previous
// version as path.bak.
func Save(path string, v any) error {
	var buf bytes.Buffer
	buf.WriteString("# Written by unifi-view-switcher. Comments are not preserved.\n")
	if err := toml.NewEncoder(&buf).Encode(v); err != nil {
		return err
	}
	mode, uid, gid := os.FileMode(0o600), -1, -1
	if old, err := os.ReadFile(path); err == nil {
		info, err := os.Stat(path)
		if err != nil {
			return err
		}
		mode = info.Mode().Perm()
		if st, ok := info.Sys().(*syscall.Stat_t); ok {
			uid, gid = int(st.Uid), int(st.Gid)
		}
		// Replaced, not overwritten: an old backup may belong to another user.
		if err := writeFile(path+".bak", old, mode, uid, gid); err != nil {
			return err
		}
	}
	return writeFile(path, buf.Bytes(), mode, uid, gid)
}

func writeFile(path string, data []byte, mode os.FileMode, uid, gid int) error {
	f, err := os.CreateTemp(filepath.Dir(path), ".tmp-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	defer f.Close()
	if _, err := f.Write(data); err != nil {
		return err
	}
	if err := f.Chmod(mode); err != nil {
		return err
	}
	// Only root can give a file away; the service already owns its own files.
	_ = f.Chown(uid, gid)
	if err := f.Sync(); err != nil {
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}

func (c *Config) FindTarget(name string) (Target, bool) {
	i := slices.IndexFunc(c.Target, func(t Target) bool { return t.Name == name })
	if i < 0 {
		return Target{}, false
	}
	return c.Target[i], true
}

func (c *Config) Validate() error {
	if c.UniFi.Host == "" {
		return errors.New("unifi.host is required")
	}
	switch c.Switch.Method {
	case MethodSlots:
	case MethodViewer:
		if c.Switch.Viewer == "" {
			return errors.New("switch.viewer is required for the viewer method")
		}
	default:
		return fmt.Errorf("switch.method must be %q or %q", MethodSlots, MethodViewer)
	}
	if c.Switch.Viewer == "" && !c.Switch.DryRun {
		return errors.New("switch.viewer is required unless dry_run is set")
	}
	if c.Switch.HoldSeconds <= 0 || c.Switch.PriorityWindow < 0 {
		return errors.New("switch.hold_seconds must be positive and priority_window_seconds not negative")
	}
	seen := map[string]bool{}
	for _, t := range c.Target {
		if t.Name == "" || seen[t.Name] {
			return fmt.Errorf("target names must be set and unique (%q)", t.Name)
		}
		seen[t.Name] = true
		if len(t.Cameras) < 1 || len(t.Cameras) > 26 {
			return fmt.Errorf("target %q needs 1 to 26 cameras", t.Name)
		}
	}
	if !seen[c.Switch.Park] {
		return fmt.Errorf("switch.park %q is not a target", c.Switch.Park)
	}
	names := map[string]bool{}
	for _, r := range c.Rule {
		switch {
		case r.Name == "" || names[r.Name]:
			return fmt.Errorf("rule names must be set and unique (%q)", r.Name)
		case !seen[r.Target]:
			return fmt.Errorf("rule %q: unknown target %q", r.Name, r.Target)
		case (r.Webhook == "") == (r.Camera == ""):
			return fmt.Errorf("rule %q: set exactly one of camera or webhook", r.Name)
		case r.Camera != "" && len(r.Types) == 0:
			return fmt.Errorf("rule %q: camera rules need types", r.Name)
		case r.HoldSeconds < 0:
			return fmt.Errorf("rule %q: hold_seconds must not be negative", r.Name)
		}
		names[r.Name] = true
	}
	return nil
}

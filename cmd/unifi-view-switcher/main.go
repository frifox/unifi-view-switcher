// Command unifi-view-switcher switches a UniFi Viewport in response to events.
package main

import (
	"bufio"
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/BurntSushi/toml"

	"github.com/frifox/unifi-view-switcher/internal/app"
	"github.com/frifox/unifi-view-switcher/internal/config"
	"github.com/frifox/unifi-view-switcher/internal/protect"
)

func main() {
	configPath := flag.String("config", "/etc/unifi-view-switcher/config.toml", "configuration file")
	secretsPath := flag.String("secrets", "/etc/unifi-view-switcher/secrets.toml", "secrets file")
	check := flag.Bool("check", false, "validate against the console (read-only) and exit")
	password := flag.Bool("set-password", false, "set the web UI password and exit")
	flag.Parse()
	if *password {
		if err := setPassword(*secretsPath); err != nil {
			slog.Error("fatal", "err", err)
			os.Exit(1)
		}
		return
	}
	if err := run(*configPath, *secretsPath, *check); err != nil {
		slog.Error("fatal", "err", err)
		os.Exit(1)
	}
}

func run(configPath, secretsPath string, check bool) error {
	if check {
		cfg, secrets, err := config.Load(configPath, secretsPath)
		if err != nil {
			return err
		}
		return checkConsole(protect.New(cfg.UniFi.Host, secrets.APIKey, cfg.UniFi.TLSFingerprint), cfg)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	m, err := app.NewManager(ctx, configPath, secretsPath)
	if err != nil {
		return err
	}
	cfg, _, err := config.Load(configPath, secretsPath)
	if err != nil {
		return err
	}
	srv := &http.Server{
		Addr: cfg.Server.Listen, Handler: m.Handler(),
		ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second, WriteTimeout: 30 * time.Second,
		IdleTimeout: 2 * time.Minute,
	}
	serveErr := make(chan error, 1)
	go func() { serveErr <- srv.ListenAndServe() }()
	slog.Info("started", "listen", cfg.Server.Listen, "method", cfg.Switch.Method, "dry_run", cfg.Switch.DryRun)

	select {
	case err = <-serveErr:
		stop()
	case <-ctx.Done():
		shutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		err = srv.Shutdown(shutdown)
	}
	m.Wait()
	if errors.Is(err, http.ErrServerClosed) {
		return nil
	}
	return err
}

// setPassword reads the UI password from the terminal and stores its hash.
func setPassword(secretsPath string) error {
	secrets := &config.Secrets{}
	if _, err := toml.DecodeFile(secretsPath, secrets); err != nil {
		return err
	}
	stty := func(arg string) {
		c := exec.Command("stty", arg)
		c.Stdin = os.Stdin
		_ = c.Run()
	}
	in := bufio.NewReader(os.Stdin)
	ask := func(prompt string) (string, error) {
		fmt.Print(prompt)
		stty("-echo")
		defer func() { stty("echo"); fmt.Println() }()
		line, err := in.ReadString('\n')
		return strings.TrimRight(line, "\r\n"), err
	}
	first, err := ask("New UI password: ")
	if err != nil {
		return err
	}
	again, err := ask("Again: ")
	if err != nil {
		return err
	}
	if first != again {
		return errors.New("the passwords differ")
	}
	if secrets.UIPassword, err = app.HashPassword(first); err != nil {
		return err
	}
	if err := config.Save(secretsPath, secrets); err != nil {
		return err
	}
	fmt.Println("Saved. Restart the service to use it: systemctl restart unifi-view-switcher")
	return nil
}

// checkConsole reports whether every configured name exists. It only reads.
func checkConsole(client *protect.Client, cfg *config.Config) error {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	sw := app.NewSwitcher(client, cfg)
	if err := sw.RefreshCameras(ctx); err != nil {
		return err
	}
	var problems []error
	for _, t := range cfg.Target {
		for _, c := range t.Cameras {
			if _, ok := sw.CameraID(c); !ok {
				problems = append(problems, fmt.Errorf("target %q: camera %q not found", t.Name, c))
			}
		}
	}
	for _, r := range cfg.Rule {
		if _, ok := sw.CameraID(r.Camera); r.Camera != "" && !ok {
			problems = append(problems, fmt.Errorf("rule %q: camera %q not found", r.Name, r.Camera))
		}
	}
	viewers, err := client.Viewers(ctx)
	if err != nil {
		return err
	}
	found := cfg.Switch.Viewer == ""
	for _, v := range viewers {
		fmt.Printf("viewer: %q (%s)\n", v.Name, v.State)
		found = found || v.Name == cfg.Switch.Viewer || v.ID == cfg.Switch.Viewer
	}
	if !found {
		problems = append(problems, fmt.Errorf("viewer %q not found", cfg.Switch.Viewer))
	}
	if err := errors.Join(problems...); err != nil {
		return err
	}
	fmt.Println("configuration matches the console")
	return nil
}

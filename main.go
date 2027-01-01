package main

import (
	"log/slog"
	"net/http"
	"os"
)

var Host = os.Getenv("HOST")
var ApiKey = os.Getenv("API_KEY")
var DefaultCamera = os.Getenv("DEFAULT_CAMERA")
var TriggerCamera = os.Getenv("TRIGGER_CAMERA")

func init() {
	// optional ENVs
	if Host == "" {
		Host = "localhost"
	}

	// required ENVs
	if ApiKey == "" {
		slog.Error("API_KEY environment variable not set")
		os.Exit(1)
	}
	if DefaultCamera == "" {
		slog.Error("DEFAULT_CAMERA environment variable not set")
		os.Exit(1)
	}
	if TriggerCamera == "" {
		slog.Error("TRIGGER_CAMERA environment variable not set")
		os.Exit(1)
	}

	Client.Host = Host
	Client.ApiKey = ApiKey

	// init & check api
	err := Client.init()
	if err != nil {
		slog.Error("Client.init()", "err", err)
		os.Exit(1)
	}
	ver, err := Client.GetAppVersion()
	if err != nil {
		slog.Error("Client.GetAppVersion()", "err", err)
		os.Exit(1)
	}
	nvr, err := Client.GetNVR()
	if err != nil {
		slog.Error("Client.GetNVR()", "err", err)
		os.Exit(1)
	}
	if ver.ApplicationVersion == "" || nvr.Name == "" {
		slog.Error("empty app ver or nvr name", "appVersion", ver.ApplicationVersion, "name", nvr.Name)
		os.Exit(1)
	}

	slog.Info("api is responding", "name", nvr.Name, "app version", ver.ApplicationVersion)
}

func main() {
	slog.Info("starting")

	// get cameras & live views
	cameras, err := Client.GetCameras()
	if err != nil {
		slog.Error("Client.GetCameras()", "err", err)
		os.Exit(1)
	}
	views, err := Client.GetLiveViews()
	if err != nil {
		slog.Error("client.GetLiveViews()", "err", err)
		os.Exit(1)
	}

	// find cameras for switching
	defaultCam, err := cameras.FindByName(DefaultCamera)
	if err != nil {
		slog.Error("cameras.FindByName(Client.DefaultCamera)", "err", err)
		os.Exit(1)
	}
	triggerCam, err := cameras.FindByName(TriggerCamera)
	if err != nil {
		slog.Error("cameras.FindByName(Client.TriggerCamera)", "err", err)
		os.Exit(1)
	}
	slog.Info("found default cam", "id", defaultCam.Id, "name", defaultCam.Name)
	slog.Info("found trigger cam", "id", triggerCam.Id, "name", triggerCam.Name)

	// find live view for switching (make one if not found)
	live, err := views.FindByName("Switched")
	if err != nil {
		live, err = Client.MakeLiveView("Switched", defaultCam.Id)
		if err != nil {
			slog.Error("Client.MakeLiveView()", "err", err)
			os.Exit(1)
		}
	}
	slog.Info("found live view", "id", live.Id, "name", live.Name)

	// prepare for switching
	Client.LiveView = live
	Client.DefaultCamera = defaultCam
	Client.TriggerCamera = triggerCam

	// triggers for switching via webhook: http://localhost:8080/switch
	http.HandleFunc("/switch", func(w http.ResponseWriter, r *http.Request) {
		slog.Warn("new request: /switch")
		go Client.HandleTriggerEvent()
	})

	slog.Info("starting event server on :8080")
	err = http.ListenAndServe(":8080", nil)
	if err != nil {
		slog.Error("listenAndServe:", "err", err)
		os.Exit(1)
	}

	slog.Info("done")
}

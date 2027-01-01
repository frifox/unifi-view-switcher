package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"time"
)

func (c *client) HandleTriggerEvent() {
	if c.TimerCtx.Err() == nil {
		c.Timer.Reset(time.Second * 10)
		slog.Info("cooldown ctx active. Refreshing cooldown")
		return
	}

	// switch to entrance
	c.TimerCtx, c.TimerCancel = context.WithCancel(context.Background())
	c.Timer = time.NewTimer(time.Second * 10)

	err := Client.SwitchViewToCamera(Client.TriggerCamera.Id)
	if err != nil {
		slog.Error("Client.SwitchViewToCamera(trigger)", "err", err)
		return
	}

	// wait for timeout
	<-c.Timer.C
	slog.Info("cooldown done, switching back")
	err = c.SwitchViewToCamera(Client.DefaultCamera.Id)
	if err != nil {
		slog.Error("Client.SwitchViewToCamera(default)", "err", err)
		return
	}

	// allow new switches
	c.TimerCancel()
}

type LiveViewPatchRequest struct {
	Name     string         `json:"name"`
	IsGlobal bool           `json:"isGlobal"`
	Layout   int            `json:"layout"`
	Slots    []LiveViewSlot `json:"slots"`
}

func (c *client) SwitchViewToCamera(cameraID string) error {
	view := c.LiveView

	request := LiveViewPatchRequest{
		Name:     view.Name,
		IsGlobal: view.IsGlobal,
		Layout:   view.Layout,
		Slots: []LiveViewSlot{{
			Cameras:       []string{cameraID},
			CycleMode:     "motion",
			CycleInterval: 0,
		}},
	}
	body, err := json.Marshal(request)
	if err != nil {
		return err
	}

	url := fmt.Sprintf("https://%s/proxy/protect/integration/v1/liveviews/%s", Host, view.Id)
	req, err := http.NewRequest("PATCH", url, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Api-Key", c.ApiKey)

	resp, err := c.client.Do(req)
	if err != nil {
		return err
	}

	body, err = io.ReadAll(resp.Body)
	if err != nil {
		return err
	}
	err = resp.Body.Close()
	if err != nil {
		return err
	}

	if resp.StatusCode != 200 {
		fmt.Println(">> " + string(body))
		return fmt.Errorf("non 200 status code: %d", resp.StatusCode)
	}

	return nil
}

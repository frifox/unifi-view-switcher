package main

import (
	"context"
	"crypto/tls"
	"net/http"
	"time"
)

var Client client

type client struct {
	// env vars
	Host   string
	ApiKey string

	// api
	client http.Client

	// used for switching
	LiveView      *LiveView
	DefaultCamera *Camera
	TriggerCamera *Camera

	// Timer for switching back to default view
	Timer       *time.Timer
	TimerCtx    context.Context
	TimerCancel context.CancelFunc
}

func (c *client) init() error {
	// ready, init http client
	c.client = http.Client{
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{
				InsecureSkipVerify: true,
			},
		},
	}

	// Timer from switching back to default camera
	c.TimerCtx, c.TimerCancel = context.WithCancel(context.Background())
	c.TimerCancel()

	return nil
}

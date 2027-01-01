package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

type CreateLiveViewRequest struct {
	Name     string         `json:"name"`
	IsGlobal bool           `json:"isGlobal"`
	Layout   int            `json:"layout"`
	Slots    []LiveViewSlot `json:"slots"`
}
type LiveViewSlot struct {
	Cameras       []string `json:"cameras"`
	CycleMode     string   `json:"cycleMode"`
	CycleInterval int      `json:"cycleInterval"`
}

func (c *client) MakeLiveView(name string, defaultCamID string) (*LiveView, error) {
	request := CreateLiveViewRequest{
		Name:     name,
		IsGlobal: true,
		Layout:   1,
		Slots: []LiveViewSlot{
			{
				Cameras:       []string{defaultCamID},
				CycleMode:     "motion",
				CycleInterval: 1,
			},
		},
	}
	reqBody, _ := json.Marshal(request)

	// build request
	url := fmt.Sprintf("https://%s/proxy/protect/integration/v1/liveviews", Host)
	req, _ := http.NewRequest("POST", url, bytes.NewReader(reqBody))
	req.Header.Set("X-Api-Key", c.ApiKey)
	req.Header.Set("Content-Type", "application/json")

	// make request
	resp, err := c.client.Do(req)
	if err != nil {
		return nil, err
	}

	// read response
	respBody, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != 200 {
		fmt.Printf("Req > %s\n", string(reqBody))
		fmt.Printf("Resp > %s\n", string(respBody))
		return nil, fmt.Errorf("non 200 status code: %d", resp.StatusCode)
	}

	// parse response
	response := LiveView{}
	err = json.Unmarshal(respBody, &response)
	if err != nil {
		return nil, err
	}

	return &response, nil
}

package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

type LiveViewsResponse []LiveView

type LiveView struct {
	Id        string
	ModelKey  string
	Name      string
	IsDefault bool
	IsGlobal  bool
	Owner     string
	Layout    int
	Slots     []struct {
		Cameras       []string
		CycleMode     string
		CycleInterval int
	}
}

func (c *client) GetLiveViews() (*LiveViewsResponse, error) {
	url := fmt.Sprintf("https://%s/proxy/protect/integration/v1/liveviews", c.Host)
	req, _ := http.NewRequest("GET", url, nil)
	req.Header.Set("X-Api-Key", c.ApiKey)

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	response := LiveViewsResponse{}
	err = json.Unmarshal(body, &response)
	if err != nil {
		return nil, err
	}

	return &response, nil
}

func (l *LiveViewsResponse) FindByName(name string) (*LiveView, error) {
	for _, view := range *l {
		if view.Name == name {
			return &view, nil
		}
	}

	return nil, fmt.Errorf("view <%s> not found", name)
}

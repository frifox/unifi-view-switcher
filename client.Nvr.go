package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

type NvrResponse struct {
	Id string
	//ModelKey         string
	Name string
	//DoorbellSettings struct {
	//	DefaultMessageText           string
	//	DefaultMessageResetTimeoutMs int
	//	CustomMessages               []interface{}
	//	CustomImages                 []interface{}
	//}
}

func (c *client) GetNVR() (*NvrResponse, error) {
	url := fmt.Sprintf("https://%s/proxy/protect/integration/v1/nvrs", c.Host)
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

	response := NvrResponse{}
	err = json.Unmarshal(body, &response)
	if err != nil {
		return nil, err
	}

	return &response, nil
}

package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

type CamerasResponse []Camera
type Camera struct {
	Id string
	//ModelKey     string
	//State        string
	Name string
	//IsMicEnabled bool
	//OsdSettings  struct {
	//	IsNameEnabled   bool
	//	IsDateEnabled   bool
	//	IsLogoEnabled   bool
	//	IsDebugEnabled  bool
	//	OverlayLocation string
	//}
	//LedSettings struct {
	//	IsEnabled bool
	//}
	//LcdMessage struct {
	//}
	//MicVolume    int
	//VideoMode    string
	//HdrType      string
	//FeatureFlags struct {
	//	SupportFullHdSnapshot bool
	//	HasHdr                bool
	//	SmartDetectTypes      []string
	//	SmartDetectAudioTypes []string
	//	VideoModes            []string
	//	HasMic                bool
	//	HasLedStatus          bool
	//	HasSpeaker            bool
	//}
	//SmartDetectSettings struct {
	//	ObjectTypes []string
	//	AudioTypes  []string
	//}
}

func (c *client) GetCameras() (*CamerasResponse, error) {
	url := fmt.Sprintf("https://%s/proxy/protect/integration/v1/cameras", c.Host)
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

	response := CamerasResponse{}
	err = json.Unmarshal(body, &response)
	if err != nil {
		return nil, err
	}

	// response is list of strings {"id1", "name1", ... "idN", "nameN"}
	//if len(response) == 0 || len(response)%2 != 0 {
	//	return nil, fmt.Errorf("unexpected response string count: %d", len(response))
	//}
	//cameras := []Camera{}
	//for i := 0; i < len(response); i += 2 {
	//	id := response[i]
	//	name := response[i+1]
	//
	//	cameras = append(cameras, Camera{Id: id, Name: name})
	//}

	return &response, nil
}

func (l *CamerasResponse) FindByName(name string) (*Camera, error) {
	for _, camera := range *l {
		if camera.Name == name {
			return &camera, nil
		}
	}

	return nil, fmt.Errorf("camera <%s> not found", name)
}

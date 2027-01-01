package protect

import "context"

type Camera struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	State string `json:"state"`
	Flags struct {
		SmartDetectTypes []string `json:"smartDetectTypes"`
	} `json:"featureFlags"`
}

type Viewer struct {
	ID       string  `json:"id"`
	Name     string  `json:"name"`
	State    string  `json:"state"`
	LiveView *string `json:"liveview"`
}

type Slot struct {
	Cameras       []string `json:"cameras"`
	CycleMode     string   `json:"cycleMode"`
	CycleInterval int      `json:"cycleInterval"`
}

type LiveView struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	IsGlobal bool   `json:"isGlobal"`
	Layout   int    `json:"layout"`
	Slots    []Slot `json:"slots"`
	Owner    string `json:"owner"` // a user ID
}

// User is a Protect user. Only what the UI shows is read.
type User struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

func (c *Client) Users(ctx context.Context) (out []User, err error) {
	return out, c.do(ctx, "GET", "users", nil, &out)
}

// LiveViewBody is what the console accepts for create and update. The spec
// lists more required fields; the legacy code showed they are not needed.
type LiveViewBody struct {
	Name     string `json:"name"`
	IsGlobal bool   `json:"isGlobal"`
	Layout   int    `json:"layout"`
	Slots    []Slot `json:"slots"`
}

func (c *Client) Cameras(ctx context.Context) (out []Camera, err error) {
	return out, c.do(ctx, "GET", "cameras", nil, &out)
}

func (c *Client) Viewers(ctx context.Context) (out []Viewer, err error) {
	return out, c.do(ctx, "GET", "viewers", nil, &out)
}

func (c *Client) LiveViews(ctx context.Context) (out []LiveView, err error) {
	return out, c.do(ctx, "GET", "liveviews", nil, &out)
}

func (c *Client) CreateLiveView(ctx context.Context, b LiveViewBody) (out LiveView, err error) {
	return out, c.do(ctx, "POST", "liveviews", b, &out)
}

func (c *Client) PatchLiveView(ctx context.Context, id string, b LiveViewBody) error {
	return c.do(ctx, "PATCH", "liveviews/"+id, b, nil)
}

func (c *Client) SetViewerLiveView(ctx context.Context, viewerID, liveViewID string) error {
	return c.do(ctx, "PATCH", "viewers/"+viewerID, map[string]string{"liveview": liveViewID}, nil)
}

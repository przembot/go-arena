package game

// ClientMessage is sent from browser to server.
type ClientMessage struct {
	Type  string  `json:"type"`
	Name  string  `json:"name,omitempty"`
	Dx    float64 `json:"dx"`    // normalized move vector x (magnitude ≤ 1.3)
	Dy    float64 `json:"dy"`    // normalized move vector y (magnitude ≤ 1.3)
	Angle float64 `json:"angle"` // facing angle in radians (cursor direction)
}

// ServerMessage is sent from server to browser.
type ServerMessage struct {
	Type        string    `json:"type"`
	Players     []Player  `json:"players,omitempty"`
	Projectiles []struct{} `json:"projectiles,omitempty"`
	ID          string    `json:"id,omitempty"`
	Color       string    `json:"color,omitempty"`
	Name        string    `json:"name,omitempty"`
}

// InputEvent carries a parsed client message together with the sender's ID.
type InputEvent struct {
	ClientID string
	Msg      ClientMessage
}

// PlayerEvent signals a player joining or leaving.
type PlayerEvent struct {
	Type   string // "join" | "leave"
	Client *Client
}

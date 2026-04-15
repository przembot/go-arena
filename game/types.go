package game

import "time"

const (
	ArenaWidth  = 1200
	ArenaHeight = 800
	PlayerSize  = 24
	PlayerSpeed = 5.0
	TickRate    = 20
	MaxPlayers  = 20

	ProjectileSpeed  = 12.0
	ProjectileSize   = 6
	ShootCooldown    = 300 * time.Millisecond
	StartingHP       = 3
	RespawnTimeSec   = 3
)

var Colors = []string{
	"#f94144", "#f3722c", "#f8961e", "#f9844a", "#f9c74f",
	"#90be6d", "#43aa8b", "#4d908e", "#577590", "#277da1",
	"#e76f51", "#2a9d8f", "#e9c46a", "#264653", "#a8dadc",
}

type Player struct {
	ID        string  `json:"id"`
	X         float64 `json:"x"`
	Y         float64 `json:"y"`
	Color     string  `json:"color"`
	Name      string  `json:"name"`
	HP        int     `json:"hp"`
	Score     int     `json:"score"`
	Angle     float64 `json:"angle"`
	Dead      bool    `json:"dead,omitempty"`
	RespawnAt int64   `json:"respawnAt,omitempty"` // unix ms
}

type Projectile struct {
	ID      string  `json:"id"`
	OwnerID string  `json:"ownerId"`
	X       float64 `json:"x"`
	Y       float64 `json:"y"`
	DX      float64 `json:"dx"`
	DY      float64 `json:"dy"`
}

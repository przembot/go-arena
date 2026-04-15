package game

import (
	"encoding/json"
	"fmt"
	"log"
	"math"
	"math/rand"
	"time"
)

// Loop owns all mutable game state and is the single writer.
// It runs in its own goroutine.
type Loop struct {
	hub         *Hub
	players     map[string]*Player
	projectiles map[string]*Projectile
	lastShot    map[string]time.Time
	projCounter int
	colorIndex  int
}

func NewLoop(hub *Hub) *Loop {
	return &Loop{
		hub:         hub,
		players:     make(map[string]*Player),
		projectiles: make(map[string]*Projectile),
		lastShot:    make(map[string]time.Time),
	}
}

func (l *Loop) nextColor() string {
	c := Colors[l.colorIndex%len(Colors)]
	l.colorIndex++
	return c
}

func randomPosition() (float64, float64) {
	margin := float64(PlayerSize) + 10
	x := margin + rand.Float64()*(ArenaWidth-2*margin)
	y := margin + rand.Float64()*(ArenaHeight-2*margin)
	return x, y
}

func (l *Loop) addPlayer(c *Client) {
	x, y := randomPosition()
	color := l.nextColor()
	p := &Player{
		ID:    c.ID,
		X:     x,
		Y:     y,
		Color: color,
		Name:  fmt.Sprintf("Player-%s", c.ID[:4]),
		HP:    StartingHP,
		Angle: 0,
	}
	l.players[c.ID] = p

	welcome := ServerMessage{Type: "welcome", ID: p.ID, Color: p.Color}
	c.Send(welcome)

	joined, _ := json.Marshal(ServerMessage{Type: "joined", Name: p.Name})
	l.hub.Broadcast(joined)
}

func (l *Loop) removePlayer(c *Client) {
	p, ok := l.players[c.ID]
	if !ok {
		return
	}
	name := p.Name
	delete(l.players, c.ID)
	delete(l.lastShot, c.ID)

	left, _ := json.Marshal(ServerMessage{Type: "left", Name: name})
	l.hub.Broadcast(left)
}

type pendingMove struct {
	dx, dy, angle float64
}

func applyMove(p *Player, m pendingMove) {
	p.X += m.dx * PlayerSpeed
	p.Y += m.dy * PlayerSpeed
	p.Angle = m.angle

	half := float64(PlayerSize) / 2
	if p.X < half {
		p.X = half
	}
	if p.X > ArenaWidth-half {
		p.X = ArenaWidth - half
	}
	if p.Y < half {
		p.Y = half
	}
	if p.Y > ArenaHeight-half {
		p.Y = ArenaHeight - half
	}
}

func (l *Loop) shoot(p *Player) {
	if last, ok := l.lastShot[p.ID]; ok && time.Since(last) < ShootCooldown {
		return
	}
	l.lastShot[p.ID] = time.Now()
	l.projCounter++

	// Spawn just in front of the barrel.
	offset := float64(PlayerSize)/2 + float64(ProjectileSize)
	l.projectiles[fmt.Sprintf("p%d", l.projCounter)] = &Projectile{
		ID:      fmt.Sprintf("p%d", l.projCounter),
		OwnerID: p.ID,
		X:       p.X + math.Cos(p.Angle)*offset,
		Y:       p.Y + math.Sin(p.Angle)*offset,
		DX:      math.Cos(p.Angle) * ProjectileSpeed,
		DY:      math.Sin(p.Angle) * ProjectileSpeed,
	}
}

func (l *Loop) tickProjectiles() {
	projHalf := float64(ProjectileSize) / 2
	playerHalf := float64(PlayerSize) / 2
	hitThresh := projHalf + playerHalf

	for id, proj := range l.projectiles {
		proj.X += proj.DX
		proj.Y += proj.DY

		if proj.X < -projHalf || proj.X > ArenaWidth+projHalf ||
			proj.Y < -projHalf || proj.Y > ArenaHeight+projHalf {
			delete(l.projectiles, id)
			continue
		}

		for _, p := range l.players {
			if p.ID == proj.OwnerID || p.Dead {
				continue
			}
			if math.Abs(proj.X-p.X) < hitThresh && math.Abs(proj.Y-p.Y) < hitThresh {
				p.HP--
				if shooter, ok := l.players[proj.OwnerID]; ok {
					shooter.Score++
				}
				if p.HP <= 0 {
					p.Dead = true
					p.HP = 0
					p.RespawnAt = time.Now().Add(RespawnTimeSec * time.Second).UnixMilli()
				}
				delete(l.projectiles, id)
				break
			}
		}
	}
}

func (l *Loop) tickRespawns() {
	now := time.Now().UnixMilli()
	for _, p := range l.players {
		if p.Dead && now >= p.RespawnAt {
			p.HP = StartingHP
			p.Dead = false
			p.RespawnAt = 0
			p.X, p.Y = randomPosition()
		}
	}
}

func (l *Loop) buildStateMsg() []byte {
	players := make([]Player, 0, len(l.players))
	for _, p := range l.players {
		players = append(players, *p)
	}
	projectiles := make([]Projectile, 0, len(l.projectiles))
	for _, proj := range l.projectiles {
		projectiles = append(projectiles, *proj)
	}
	data, err := json.Marshal(ServerMessage{
		Type:        "state",
		Players:     players,
		Projectiles: projectiles,
	})
	if err != nil {
		log.Printf("state marshal error: %v", err)
		return nil
	}
	return data
}

// resolvePlayerCollisions reverts any move that caused a player-player overlap.
// Only players that actually moved this tick are candidates for revert.
func (l *Loop) resolvePlayerCollisions(moved map[string]bool, oldPos map[string][2]float64) {
	alive := make([]*Player, 0, len(l.players))
	for _, p := range l.players {
		if !p.Dead {
			alive = append(alive, p)
		}
	}

	for i := 0; i < len(alive); i++ {
		for j := i + 1; j < len(alive); j++ {
			a, b := alive[i], alive[j]
			if math.Abs(a.X-b.X) < float64(PlayerSize) && math.Abs(a.Y-b.Y) < float64(PlayerSize) {
				if moved[a.ID] {
					op := oldPos[a.ID]
					a.X, a.Y = op[0], op[1]
				}
				if moved[b.ID] {
					op := oldPos[b.ID]
					b.X, b.Y = op[0], op[1]
				}
			}
		}
	}
}

// Run is the main game loop. Call in its own goroutine.
func (l *Loop) Run() {
	ticker := time.NewTicker(time.Second / TickRate)
	defer ticker.Stop()

	pendingMoves := make(map[string]pendingMove)

	for {
		select {
		case ev := <-l.hub.PlayerEvents():
			switch ev.Type {
			case "join":
				l.addPlayer(ev.Client)
			case "leave":
				l.removePlayer(ev.Client)
			}

		case input := <-l.hub.InputCh:
			p, ok := l.players[input.ClientID]
			if !ok {
				continue
			}
			switch input.Msg.Type {
			case "move":
				if p.Dead {
					break
				}
				if _, exists := pendingMoves[input.ClientID]; !exists {
					pendingMoves[input.ClientID] = pendingMove{
						dx:    input.Msg.Dx,
						dy:    input.Msg.Dy,
						angle: input.Msg.Angle,
					}
				}
				p.Angle = input.Msg.Angle
			case "aim":
				p.Angle = input.Msg.Angle
			case "shoot":
				if !p.Dead {
					l.shoot(p)
				}
			case "name":
				if input.Msg.Name != "" {
					p.Name = input.Msg.Name
				}
			}

		case <-ticker.C:
			moved := make(map[string]bool, len(pendingMoves))
			oldPos := make(map[string][2]float64, len(pendingMoves))
			for id, m := range pendingMoves {
				if p, ok := l.players[id]; ok && !p.Dead {
					oldPos[id] = [2]float64{p.X, p.Y}
					applyMove(p, m)
					moved[id] = true
				}
			}
			pendingMoves = make(map[string]pendingMove)
			l.resolvePlayerCollisions(moved, oldPos)

			l.tickProjectiles()
			l.tickRespawns()

			if data := l.buildStateMsg(); data != nil {
				l.hub.Broadcast(data)
			}
		}
	}
}

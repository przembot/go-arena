package game

import (
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"time"
)

// Loop owns all mutable game state and is the single writer.
// It runs in its own goroutine.
type Loop struct {
	hub        *Hub
	players    map[string]*Player
	colorIndex int
}

func NewLoop(hub *Hub) *Loop {
	return &Loop{
		hub:     hub,
		players: make(map[string]*Player),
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
		HP:    100,
		Angle: 0,
	}
	l.players[c.ID] = p

	// Send welcome to the joining client.
	welcome := ServerMessage{
		Type:  "welcome",
		ID:    p.ID,
		Color: p.Color,
	}
	c.Send(welcome)

	// Broadcast joined to everyone else.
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

	// Clamp to arena bounds.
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

func (l *Loop) buildStateMsg() []byte {
	players := make([]Player, 0, len(l.players))
	for _, p := range l.players {
		players = append(players, *p)
	}
	msg := ServerMessage{
		Type:    "state",
		Players: players,
	}
	data, err := json.Marshal(msg)
	if err != nil {
		log.Printf("state marshal error: %v", err)
		return nil
	}
	return data
}

// Run is the main game loop. Call in its own goroutine.
func (l *Loop) Run() {
	ticker := time.NewTicker(time.Second / TickRate)
	defer ticker.Stop()

	// pendingMoves stores at most one move per player per tick.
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
				// Cap at 1 move per tick per player.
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
			case "name":
				if input.Msg.Name != "" {
					p.Name = input.Msg.Name
				}
			}

		case <-ticker.C:
			// Apply queued moves.
			for id, m := range pendingMoves {
				if p, ok := l.players[id]; ok {
					applyMove(p, m)
				}
			}
			pendingMoves = make(map[string]pendingMove)

			// Broadcast state snapshot.
			if data := l.buildStateMsg(); data != nil {
				l.hub.Broadcast(data)
			}
		}
	}
}

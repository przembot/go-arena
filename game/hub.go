package game

// Hub maintains the set of active clients and routes messages between them
// and the game loop. It runs in its own goroutine.
type Hub struct {
	clients      map[*Client]bool
	register     chan *Client
	unregister   chan *Client
	broadcast    chan []byte   // game loop → all clients
	playerEvents chan PlayerEvent // hub → game loop (join/leave)
	InputCh      chan InputEvent  // readPumps → game loop
}

func NewHub() *Hub {
	return &Hub{
		clients:      make(map[*Client]bool),
		register:     make(chan *Client),
		unregister:   make(chan *Client),
		broadcast:    make(chan []byte, 256),
		playerEvents: make(chan PlayerEvent, 64),
		InputCh:      make(chan InputEvent, 256),
	}
}

func (h *Hub) Register(c *Client) {
	h.register <- c
}

func (h *Hub) Unregister(c *Client) {
	h.unregister <- c
}

func (h *Hub) PlayerEvents() <-chan PlayerEvent {
	return h.playerEvents
}

func (h *Hub) Broadcast(msg []byte) {
	h.broadcast <- msg
}

// Run processes register/unregister/broadcast events. Must be called in its
// own goroutine.
func (h *Hub) Run() {
	for {
		select {
		case c := <-h.register:
			h.clients[c] = true
			h.playerEvents <- PlayerEvent{Type: "join", Client: c}

		case c := <-h.unregister:
			if _, ok := h.clients[c]; ok {
				delete(h.clients, c)
				close(c.send)
				h.playerEvents <- PlayerEvent{Type: "leave", Client: c}
			}

		case msg := <-h.broadcast:
			for c := range h.clients {
				select {
				case c.send <- msg:
				default:
					// slow client — drop and disconnect
					close(c.send)
					delete(h.clients, c)
				}
			}
		}
	}
}

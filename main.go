package main

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"log"
	"net/http"

	"go-arena/game"

	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin:     func(r *http.Request) bool { return true },
}

func newID() string {
	b := make([]byte, 4)
	rand.Read(b)
	return hex.EncodeToString(b)
}

func wsHandler(hub *game.Hub) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			log.Printf("upgrade error: %v", err)
			return
		}

		client := game.NewClient(newID(), hub, conn)
		hub.Register(client)

		go client.WritePump()
		go client.ReadPump()
	}
}

func main() {
	hub := game.NewHub()
	loop := game.NewLoop(hub)

	go hub.Run()
	go loop.Run()

	http.Handle("/", http.FileServer(http.Dir("static")))
	http.HandleFunc("/ws", wsHandler(hub))
	http.HandleFunc("/config", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{
			"arenaWidth":      game.ArenaWidth,
			"arenaHeight":     game.ArenaHeight,
			"playerSize":      game.PlayerSize,
			"playerSpeed":     game.PlayerSpeed,
			"tickRate":        game.TickRate,
			"maxPlayers":      game.MaxPlayers,
			"projectileSize":  game.ProjectileSize,
			"startingHP":      game.StartingHP,
			"respawnTimeSec":  game.RespawnTimeSec,
			"shootCooldownMs": game.ShootCooldown.Milliseconds(),
		})
	})

	log.Println("Listening on :8090")
	if err := http.ListenAndServe(":8090", nil); err != nil {
		log.Fatal(err)
	}
}

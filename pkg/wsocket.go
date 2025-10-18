package pkg

import (
	"net/http"
	"sync"

	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin:     func(r *http.Request) bool { return true },
}

type Message struct {
	Type string      `json:"type"`
	Data interface{} `json:"data,omitempty"`
}

type ClientConn struct {
	conn     *websocket.Conn
	playerID string
	name     string
	game     *Game
	sendMu   sync.Mutex
	server   *Server
}

func (c *ClientConn) Send(msg Message) {
	c.sendMu.Lock()
	defer c.sendMu.Unlock()
	c.conn.WriteJSON(msg)
}

func (c *ClientConn) SubscribeToGame(g *Game) {
	c.game = g
	g.AddClient(c)
	// send initial state
	g.mu.RLock()
	snapshot := map[string]interface{}{
		"id":      g.ID,
		"board":   g.Board,
		"next":    g.Next,
		"status":  g.Status,
		"winner":  g.Winner,
		"players": g.Players,
	}
	g.mu.RUnlock()
	c.Send(Message{Type: "state", Data: snapshot})
}

func cReadLoop(c *ClientConn) {
	defer func() {
		if c.game != nil {
			c.game.RemoveClient(c)
		}
		c.conn.Close()
	}()

	for {
		var raw map[string]interface{}
		if err := c.conn.ReadJSON(&raw); err != nil {
			// log.Printf("ws read error: %v", err)
			return
		}
		typI, ok := raw["type"]
		if !ok {
			c.Send(Message{Type: "error", Data: "missing type"})
			continue
		}
		typ := typI.(string)
		switch typ {
		case "move":
			val, ok := raw["cell"]
			if !ok {
				c.Send(Message{Type: "error", Data: "missing cell"})
				continue
			}
			// float64 from JSON numbers
			cell := int(val.(float64))
			if c.game == nil {
				c.Send(Message{Type: "error", Data: "not in a game"})
				continue
			}
			// find player's role
			role := ""
			c.game.mu.RLock()
			for k, p := range c.game.Players {
				if p.ID == c.playerID {
					role = k
					break
				}
			}
			c.game.mu.RUnlock()
			if role == "" {
				c.Send(Message{Type: "error", Data: "you're not part of this game"})
				continue
			}
			if err := c.game.DoMove(role, cell); err != nil {
				c.Send(Message{Type: "error", Data: err.Error()})
				continue
			}
			// broadcast updated state
			c.game.mu.RLock()
			snap := map[string]interface{}{
				"id":      c.game.ID,
				"board":   c.game.Board,
				"next":    c.game.Next,
				"status":  c.game.Status,
				"winner":  c.game.Winner,
				"players": c.game.Players,
			}
			c.game.mu.RUnlock()
			c.game.Broadcast(Message{Type: "state", Data: snap})

			// if finished, update leaderboard
			if c.game.Status == "finished" {
				c.server.applyResult(c.game)
			}

		case "resign":
			if c.game == nil {
				c.Send(Message{Type: "error", Data: "not in game"})
				continue
			}
			role := ""
			c.game.mu.RLock()
			for k, p := range c.game.Players {
				if p.ID == c.playerID {
					role = k
					break
				}
			}
			c.game.mu.RUnlock()
			if role == "" {
				c.Send(Message{Type: "error", Data: "not part of game"})
				continue
			}
			// opponent wins
			winner := "X"
			if role == "X" {
				winner = "O"
			}
			c.game.mu.Lock()
			c.game.Status = "finished"
			c.game.Winner = winner
			c.game.mu.Unlock()
			c.game.Broadcast(Message{Type: "state", Data: c.game})
			c.server.applyResult(c.game)

		default:
			c.Send(Message{Type: "error", Data: "unknown type"})
		}
	}
}

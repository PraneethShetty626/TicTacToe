package pkg

import (
	"fmt"
	"math/rand"
	"sync"
)

type Game struct {
	mu      sync.RWMutex       `json:"-"`
	ID      string             `json:"id"`
	Board   [9]string          `json:"board"`
	Next    string             `json:"next"`   // "X" or "O"
	Status  string             `json:"status"` // "playing" | "finished"
	Winner  string             `json:"winner"` // "X","O","draw",""
	Players map[string]*Player `json:"players"`
	// WS broadcast management
	clients map[*ClientConn]bool
}

func NewGame() *Game {
	return &Game{
		ID:      fmt.Sprintf("%d", rand.Int63()),
		Board:   [9]string{"", "", "", "", "", "", "", "", ""},
		Next:    "X",
		Status:  "playing",
		Winner:  "",
		Players: map[string]*Player{},
		clients: make(map[*ClientConn]bool),
	}
}

func (g *Game) SetPlayer(role string, p *Player) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.Players[role] = p
}

func (g *Game) AddClient(c *ClientConn) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.clients[c] = true
}

func (g *Game) RemoveClient(c *ClientConn) {
	g.mu.Lock()
	defer g.mu.Unlock()
	delete(g.clients, c)
}

func (g *Game) Broadcast(msg Message) {
	g.mu.RLock()
	defer g.mu.RUnlock()
	for c := range g.clients {
		c.Send(msg)
	}
}

func (g *Game) DoMove(role string, cell int) error {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.Status != "playing" {
		return fmt.Errorf("game not in playing state")
	}
	if role != g.Next {
		return fmt.Errorf("not your turn")
	}
	if cell < 0 || cell >= 9 {
		return fmt.Errorf("invalid cell")
	}
	if g.Board[cell] != "" {
		return fmt.Errorf("cell already taken")
	}
	g.Board[cell] = role
	if winner := checkWinner(g.Board); winner != "" {
		g.Status = "finished"
		g.Winner = winner
	} else if boardFull(g.Board) {
		g.Status = "finished"
		g.Winner = "draw"
	} else {
		if g.Next == "X" {
			g.Next = "O"
		} else {
			g.Next = "X"
		}
	}
	return nil
}

func boardFull(b [9]string) bool {
	for _, c := range b {
		if c == "" {
			return false
		}
	}
	return true
}

func checkWinner(b [9]string) string {
	wins := [8][3]int{
		{0, 1, 2}, {3, 4, 5}, {6, 7, 8},
		{0, 3, 6}, {1, 4, 7}, {2, 5, 8},
		{0, 4, 8}, {2, 4, 6},
	}
	for _, w := range wins {
		a, b1, c := b[w[0]], b[w[1]], b[w[2]]
		if a != "" && a == b1 && a == c {
			return a
		}
	}
	return ""
}

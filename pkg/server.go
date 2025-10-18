package pkg

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sync"

	"github.com/gorilla/mux"
)

type Server struct {
	mu          sync.RWMutex
	games       map[string]*Game
	queue       []*WaitingPlayer
	queueMu     sync.Mutex
	leaderboard map[string]*Stats
}

func NewServer() *Server {
	return &Server{
		games:       make(map[string]*Game),
		queue:       make([]*WaitingPlayer, 0),
		leaderboard: make(map[string]*Stats),
	}
}

func (s *Server) HandleMatchmake(w http.ResponseWriter, r *http.Request) {
	var req MatchmakeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	wp := &WaitingPlayer{ID: req.PlayerID, Name: req.DisplayName}
	// Add to queue, then try match
	s.queueMu.Lock()
	s.queue = append(s.queue, wp)
	pos := len(s.queue)
	s.queueMu.Unlock()

	// Try to match immediately
	var res GenericResponse

	if s.tryMatch() {
		res = GenericResponse{Status: "matched"}

	} else {
		res = GenericResponse{Status: "queued", QueuePos: pos}
	}

	fmt.Println(res)

	json.NewEncoder(w).Encode(res)
}

func (s *Server) HandleCreate(w http.ResponseWriter, r *http.Request) {
	var req CreateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	game := NewGame()
	// create game with player as X
	p := &Player{ID: req.PlayerID, Name: req.DisplayName}
	game.SetPlayer("X", p)
	s.mu.Lock()
	s.games[game.ID] = game
	s.mu.Unlock()

	res := GenericResponse{Status: "created", GameID: game.ID, Role: "X"}
	json.NewEncoder(w).Encode(res)
}

func (s *Server) tryMatch() bool {
	s.queueMu.Lock()
	defer s.queueMu.Unlock()

	// need at least two distinct players
	if len(s.queue) < 2 {
		return false
	}

	// find first pair of distinct players (i < j)
	var i, j int = -1, -1
	for a := 0; a < len(s.queue); a++ {
		for b := a + 1; b < len(s.queue); b++ {
			if s.queue[a].ID != s.queue[b].ID {
				i = a
				j = b
				break
			}
		}
		if i != -1 {
			break
		}
	}

	// no valid pair found
	if i == -1 {
		return false
	}

	// extract p1 and p2
	p1 := s.queue[i]
	p2 := s.queue[j]

	// remove indices j and i from queue preserving order
	newQueue := make([]*WaitingPlayer, 0, len(s.queue)-2)
	for idx, v := range s.queue {
		if idx == i || idx == j {
			continue
		}
		newQueue = append(newQueue, v)
	}
	s.queue = newQueue

	// create game
	g := NewGame()
	g.SetPlayer("X", &Player{ID: p1.ID, Name: p1.Name})
	g.SetPlayer("O", &Player{ID: p2.ID, Name: p2.Name})

	s.mu.Lock()
	s.games[g.ID] = g
	s.mu.Unlock()

	// notify websocket-connected players if present
	if p1.Conn != nil {
		p1.Conn.Send(Message{Type: "info", Data: map[string]interface{}{"message": "matched", "game_id": g.ID, "role": "X"}})
		p1.Conn.SubscribeToGame(g)
	}
	if p2.Conn != nil {
		p2.Conn.Send(Message{Type: "info", Data: map[string]interface{}{"message": "matched", "game_id": g.ID, "role": "O"}})
		p2.Conn.SubscribeToGame(g)
	}

	return true
}

func (s *Server) HandleGetGame(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]
	s.mu.RLock()
	g, ok := s.games[id]
	s.mu.RUnlock()
	if !ok {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	// create safe snapshot without mutex
	g.mu.RLock()
	gameSnapshot := map[string]interface{}{
		"id":      g.ID,
		"board":   g.Board,
		"next":    g.Next,
		"status":  g.Status,
		"winner":  g.Winner,
		"players": g.Players,
	}
	g.mu.RUnlock()
	json.NewEncoder(w).Encode(gameSnapshot)
}

func (s *Server) HandleLeaderboard(w http.ResponseWriter, r *http.Request) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	// simple list
	out := make([]*Stats, 0, len(s.leaderboard))
	for _, v := range s.leaderboard {
		out = append(out, v)
	}
	json.NewEncoder(w).Encode(out)
}

func (s *Server) applyResult(g *Game) {
	s.mu.Lock()
	defer s.mu.Unlock()

	// ensure players exist
	var pidX, pidO, nameX, nameO string
	if p, ok := g.Players["X"]; ok {
		pidX = p.ID
		nameX = p.Name
	}
	if p, ok := g.Players["O"]; ok {
		pidO = p.ID
		nameO = p.Name
	}
	switch g.Winner {
	case "X":
		s.addWin(pidX, nameX)
		s.addLoss(pidO, nameO)
	case "O":
		s.addWin(pidO, nameO)
		s.addLoss(pidX, nameX)
	case "draw":
		s.addDraw(pidX, nameX)
		s.addDraw(pidO, nameO)
	}
}

func (s *Server) addWin(playerID, name string) {
	st, ok := s.leaderboard[playerID]
	if !ok {
		st = &Stats{PlayerID: playerID, Name: name}
		s.leaderboard[playerID] = st
	}
	st.Wins++
	st.Score += 3
}
func (s *Server) addLoss(playerID, name string) {
	st, ok := s.leaderboard[playerID]
	if !ok {
		st = &Stats{PlayerID: playerID, Name: name}
		s.leaderboard[playerID] = st
	}
	st.Losses++
}
func (s *Server) addDraw(playerID, name string) {
	st, ok := s.leaderboard[playerID]
	if !ok {
		st = &Stats{PlayerID: playerID, Name: name}
		s.leaderboard[playerID] = st
	}
	st.Draws++
	st.Score += 1
}

func (s *Server) HandleJoin(w http.ResponseWriter, r *http.Request) {
	var req JoinRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}

	s.mu.Lock()
	game, ok := s.games[req.GameID]
	s.mu.Unlock()
	if !ok {
		http.Error(w, "game not found", http.StatusNotFound)
		return
	}

	game.mu.Lock()
	defer game.mu.Unlock()

	// if player is already in game, return their role
	for role, p := range game.Players {
		if p != nil && p.ID == req.PlayerID {
			json.NewEncoder(w).Encode(GenericResponse{Status: "joined", GameID: game.ID, Role: role})
			return
		}
	}

	// try to place player into an empty slot
	if _, ok := game.Players["X"]; !ok || game.Players["X"] == nil || game.Players["X"].ID == "" {
		game.Players["X"] = &Player{ID: req.PlayerID, Name: req.DisplayName}
		json.NewEncoder(w).Encode(GenericResponse{Status: "joined", GameID: game.ID, Role: "X"})
		return
	}
	if _, ok := game.Players["O"]; !ok || game.Players["O"] == nil || game.Players["O"].ID == "" {
		game.Players["O"] = &Player{ID: req.PlayerID, Name: req.DisplayName}
		json.NewEncoder(w).Encode(GenericResponse{Status: "joined", GameID: game.ID, Role: "O"})
		return
	}

	// both slots taken
	http.Error(w, "game full", http.StatusConflict)
}

func (s *Server) HandleWS(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	playerID := q.Get("player_id")
	name := q.Get("name")
	gameID := q.Get("game_id")

	ws, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println("upgrade:", err)
		return
	}
	client := &ClientConn{conn: ws, playerID: playerID, name: name, server: s}
	// register optionally to waiting queue if game_id missing
	if gameID == "" {
		// put into waiting queue with connection attached
		wp := &WaitingPlayer{ID: playerID, Name: name, Conn: client}
		s.queueMu.Lock()
		s.queue = append(s.queue, wp)
		s.queueMu.Unlock()
		// try to match
		s.tryMatch()
	} else {
		s.mu.RLock()
		game, ok := s.games[gameID]
		s.mu.RUnlock()
		if !ok {
			client.Send(Message{Type: "error", Data: "game not found"})
			ws.Close()
			return
		}
		client.SubscribeToGame(game)
	}

	// read loop
	go cReadLoop(client)
}

package pkg

type PlayerInfo struct {
	ID   string `json:"player_id"`
	Name string `json:"display_name"`
}

type MatchmakeRequest struct {
	PlayerID    string `json:"player_id"`
	DisplayName string `json:"display_name"`
}

type CreateRequest struct {
	PlayerID    string `json:"player_id"`
	DisplayName string `json:"display_name"`
	Private     bool   `json:"private"`
}

type GenericResponse struct {
	Status   string `json:"status,omitempty"`
	QueuePos int    `json:"queue_pos,omitempty"`
	GameID   string `json:"game_id,omitempty"`
	Role     string `json:"role,omitempty"`
	Message  string `json:"message,omitempty"`
}

type Stats struct {
	PlayerID string `json:"player_id"`
	Name     string `json:"name"`
	Wins     int    `json:"wins"`
	Losses   int    `json:"losses"`
	Draws    int    `json:"draws"`
	Score    int    `json:"score"`
}

type WaitingPlayer struct {
	ID   string
	Name string
	Conn *ClientConn // optional: if WS already open
}

type Player struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type JoinRequest struct {
	PlayerID    string `json:"player_id"`
	DisplayName string `json:"display_name"`
	GameID      string `json:"game_id"`
}

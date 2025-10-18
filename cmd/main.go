package main

import (
	"log"
	"net/http"

	"github.com/gorilla/mux"
	"github.com/praneethshetty626/tictactoe/pkg"
)

func main() {

	srv := pkg.NewServer()
	r := mux.NewRouter()

	// API routes
	api := r.PathPrefix("/api/v1").Subrouter()
	api.HandleFunc("/matchmake", srv.HandleMatchmake).Methods("POST")
	api.HandleFunc("/create", srv.HandleCreate).Methods("POST")
	api.HandleFunc("/game/{id}", srv.HandleGetGame).Methods("GET")
	api.HandleFunc("/leaderboard", srv.HandleLeaderboard).Methods("GET")
	api.HandleFunc("/join", srv.HandleJoin).Methods("POST")
	// Websocket endpoint
	r.HandleFunc("/ws", srv.HandleWS)

	// Serve static files from web directory
	r.PathPrefix("/").Handler(http.FileServer(http.Dir("./")))

	addr := ":8080"
	log.Printf("server listening on %s", addr)
	log.Printf("web interface available at http://localhost%s", addr)
	log.Fatal(http.ListenAndServe(addr, r))
}

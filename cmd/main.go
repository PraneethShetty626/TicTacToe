package main

import (
	"flag"
	"log"
	"net/http"
	"os"

	"github.com/gorilla/mux"
	"github.com/praneethshetty626/tictactoe/pkg"
)

func main() {
	// Command line flags
	var (
		port   = flag.String("port", "8080", "Port to run the server on")
		webDir = flag.String("web", "./web", "Path to web directory containing static files")
		addr   = flag.String("addr", "", "Address to bind to (default: all interfaces)")
	)
	flag.Parse()

	// Get port from environment variable if set (useful for cloud deployments)
	if envPort := os.Getenv("PORT"); envPort != "" {
		*port = envPort
	}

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

	// Serve static files from specified web directory
	r.PathPrefix("/").Handler(http.FileServer(http.Dir(*webDir)))

	bindAddr := *addr + ":" + *port
	log.Printf("server listening on %s", bindAddr)
	log.Printf("serving static files from: %s", *webDir)
	log.Printf("web interface available at http://localhost:%s", *port)
	log.Fatal(http.ListenAndServe(bindAddr, r))
}

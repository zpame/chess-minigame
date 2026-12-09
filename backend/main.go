package main

import (
	"log"
	"net/http"
)

func main() {
	if err := initDatabase(); err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	if err := ensureGameColumns(); err != nil {
		log.Fatal(err)
	}

	if err := loadOrCreateGame(); err != nil {
		log.Fatal(err)
	}

	http.HandleFunc("GET /api/board", GetBoardHandler)
	http.HandleFunc("GET /api/moves", GetAvailableMovesHandler)
	http.HandleFunc("POST /api/move", MoveHandler)
	http.HandleFunc("POST /api/new-game", NewGameHandler)
	http.HandleFunc("POST /api/cpu-move", CPUMoveHandler)

	log.Println("Backend running on port 8080")

	log.Fatal(http.ListenAndServe(":8080", nil))
}

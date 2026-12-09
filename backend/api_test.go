package main

import (
	"chess-backend/game"
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestGetAvailableMovesHandler(t *testing.T) {
	game.InitializeGame()

	request := httptest.NewRequest("GET", "/api/moves?row=6&column=4", nil)
	response := httptest.NewRecorder()
	GetAvailableMovesHandler(response, request)

	if response.Code != 200 {
		t.Fatalf("GetAvailableMovesHandler() status = %d, want 200", response.Code)
	}

	var moves []squarePosition
	if err := json.NewDecoder(response.Body).Decode(&moves); err != nil {
		t.Fatalf("decode available moves: %v", err)
	}
	if len(moves) != 2 {
		t.Fatalf("available move count = %d, want 2", len(moves))
	}
	if moves[0] != (squarePosition{Row: 4, Column: 4}) ||
		moves[1] != (squarePosition{Row: 5, Column: 4}) {
		t.Fatalf("available moves = %#v, want e4 and e3", moves)
	}
}

func TestGetAvailableMovesHandlerRejectsWrongTurn(t *testing.T) {
	game.InitializeGame()

	request := httptest.NewRequest("GET", "/api/moves?row=1&column=4", nil)
	response := httptest.NewRecorder()
	GetAvailableMovesHandler(response, request)

	if response.Code != 200 {
		t.Fatalf("GetAvailableMovesHandler() status = %d, want 200", response.Code)
	}

	var moves []squarePosition
	if err := json.NewDecoder(response.Body).Decode(&moves); err != nil {
		t.Fatalf("decode available moves: %v", err)
	}
	if len(moves) != 0 {
		t.Fatalf("available move count = %d, want 0 for the player whose turn it is not", len(moves))
	}
}

func TestMoveHandlerLeavesIllegalMoveUnchanged(t *testing.T) {
	game.InitializeGame()

	request := httptest.NewRequest(
		"POST",
		"/api/move",
		strings.NewReader(`{"fromRow":6,"fromColumn":4,"toRow":3,"toColumn":4}`),
	)
	response := httptest.NewRecorder()
	MoveHandler(response, request)

	if response.Code != 400 {
		t.Fatalf("MoveHandler() status = %d, want 400", response.Code)
	}
	if game.GetPiece(6, 4) == nil || game.GetPiece(6, 4).Type != game.Pawn {
		t.Fatal("illegal move changed the source square")
	}
	if game.GetPiece(3, 4) != nil {
		t.Fatal("illegal move changed the destination square")
	}
	if game.GetCurrentTurn() != game.White {
		t.Fatalf("current turn = %q after illegal move, want %q", game.GetCurrentTurn(), game.White)
	}
}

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

func TestWriteGameStateSerializesLowercaseTurn(t *testing.T) {
	game.InitializeGame()
	response := httptest.NewRecorder()

	writeGameState(response, game.GetBoardForStorageInDatabase())

	var state gameStateResponse
	if err := json.NewDecoder(response.Body).Decode(&state); err != nil {
		t.Fatalf("decode game state: %v", err)
	}
	if state.CurrentTurn != "white" {
		t.Fatalf("currentTurn = %q, want %q", state.CurrentTurn, "white")
	}
	if state.Status != "ongoing" || state.InCheck {
		t.Fatalf("starting game state = status %q, inCheck %t; want ongoing and not in check", state.Status, state.InCheck)
	}
}

func TestWriteGameStateIncludesCheckedKingAndCheckmate(t *testing.T) {
	game.InitializeGame()
	for row := 0; row < 8; row++ {
		for column := 0; column < 8; column++ {
			game.SetPiece(row, column, nil)
		}
	}
	game.SetPiece(0, 7, &game.Piece{Type: game.King, Color: game.Black})
	game.SetPiece(1, 6, &game.Piece{Type: game.Queen, Color: game.White})
	game.SetPiece(2, 5, &game.Piece{Type: game.King, Color: game.White})
	game.ChangeTurn()
	response := httptest.NewRecorder()

	writeGameState(response, game.GetBoardForStorageInDatabase())

	var state gameStateResponse
	if err := json.NewDecoder(response.Body).Decode(&state); err != nil {
		t.Fatalf("decode game state: %v", err)
	}
	if state.Status != "checkmate" || !state.InCheck {
		t.Fatalf("game state = status %q, inCheck %t; want checkmate and in check", state.Status, state.InCheck)
	}
	if state.CheckedKing == nil || *state.CheckedKing != (squarePosition{Row: 0, Column: 7}) {
		t.Fatalf("checked king = %#v, want square (0, 7)", state.CheckedKing)
	}
}

func TestParsePromotionAllowsOnlyNonKingPieces(t *testing.T) {
	for _, name := range []string{"queen", "rook", "bishop", "knight"} {
		if _, err := parsePromotion(name); err != nil {
			t.Errorf("parsePromotion(%q) error = %v", name, err)
		}
	}
	if _, err := parsePromotion("king"); err == nil {
		t.Error("parsePromotion(\"king\") succeeded, want error")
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

func TestMoveHandlerBlocksHumanMoveDuringCpuTurn(t *testing.T) {
	game.InitializeGame()
	game.ChangeTurn()
	activeGameMode = "cpu"
	t.Cleanup(func() {
		activeGameMode = "self"
	})

	request := httptest.NewRequest(
		"POST",
		"/api/move",
		strings.NewReader(`{"fromRow":1,"fromColumn":0,"toRow":2,"toColumn":0}`),
	)
	response := httptest.NewRecorder()
	MoveHandler(response, request)

	if response.Code != 400 {
		t.Fatalf("MoveHandler() status = %d, want 400 while CPU is to move", response.Code)
	}
	if game.GetPiece(1, 0) == nil || game.GetPiece(1, 0).Type != game.Pawn {
		t.Fatal("blocked human move changed the source square")
	}
	if game.GetCurrentTurn() != game.Black {
		t.Fatalf("current turn = %q after blocked move, want %q", game.GetCurrentTurn(), game.Black)
	}
}

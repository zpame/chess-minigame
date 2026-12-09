package game

import "testing"

func TestValidatePieceMoves(t *testing.T) {
	tests := []struct {
		name     string
		piece    PieceType
		move     Move
		blockers [][2]int
		want     bool
	}{
		{
			name:  "rook along row",
			piece: Rook,
			move:  Move{FromRow: 4, FromColumn: 1, ToRow: 4, ToColumn: 5},
			want:  true,
		},
		{
			name:     "rook blocked along row",
			piece:    Rook,
			move:     Move{FromRow: 4, FromColumn: 1, ToRow: 4, ToColumn: 5},
			blockers: [][2]int{{4, 3}},
		},
		{
			name:  "knight in L shape",
			piece: Knight,
			move:  Move{FromRow: 4, FromColumn: 4, ToRow: 2, ToColumn: 5},
			want:  true,
		},
		{
			name:  "knight invalid shape",
			piece: Knight,
			move:  Move{FromRow: 4, FromColumn: 4, ToRow: 2, ToColumn: 6},
		},
		{
			name:  "bishop diagonal",
			piece: Bishop,
			move:  Move{FromRow: 4, FromColumn: 1, ToRow: 1, ToColumn: 4},
			want:  true,
		},
		{
			name:     "bishop blocked diagonal",
			piece:    Bishop,
			move:     Move{FromRow: 4, FromColumn: 1, ToRow: 1, ToColumn: 4},
			blockers: [][2]int{{3, 2}},
		},
		{
			name:  "queen diagonal",
			piece: Queen,
			move:  Move{FromRow: 4, FromColumn: 1, ToRow: 1, ToColumn: 4},
			want:  true,
		},
		{
			name:  "queen along column",
			piece: Queen,
			move:  Move{FromRow: 1, FromColumn: 4, ToRow: 5, ToColumn: 4},
			want:  true,
		},
		{
			name:  "king one square",
			piece: King,
			move:  Move{FromRow: 4, FromColumn: 4, ToRow: 3, ToColumn: 5},
			want:  true,
		},
		{
			name:  "king more than one square",
			piece: King,
			move:  Move{FromRow: 4, FromColumn: 4, ToRow: 2, ToColumn: 4},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			InitializeGame()
			board = [8][8]*Piece{}
			SetPiece(test.move.FromRow, test.move.FromColumn, &Piece{Type: test.piece, Color: White})
			for _, blocker := range test.blockers {
				SetPiece(blocker[0], blocker[1], &Piece{Type: Pawn, Color: Black})
			}

			if got := ValidateMove(test.move); got != test.want {
				t.Errorf("ValidateMove() = %t, want %t", got, test.want)
			}
		})
	}
}

func TestMovePieceTurnHandling(t *testing.T) {
	InitializeGame()
	SetPiece(1, 1, &Piece{Type: Knight, Color: Black})

	blackMove := Move{FromRow: 1, FromColumn: 1, ToRow: 3, ToColumn: 2}
	if ValidateMove(blackMove) {
		t.Fatal("ValidateMove() accepted a move from the player whose turn it is not")
	}
	if MovePiece(blackMove) {
		t.Fatal("MovePiece() accepted a move from the player whose turn it is not")
	}
	if GetCurrentTurn() != White {
		t.Fatalf("GetCurrentTurn() = %q after invalid move, want %q", GetCurrentTurn(), White)
	}

	SetPiece(4, 4, &Piece{Type: Knight, Color: White})
	whiteMove := Move{FromRow: 4, FromColumn: 4, ToRow: 2, ToColumn: 5}
	if !MovePiece(whiteMove) {
		t.Fatal("MovePiece() rejected a valid move for the current player")
	}
	if GetCurrentTurn() != Black {
		t.Fatalf("GetCurrentTurn() = %q after white move, want %q", GetCurrentTurn(), Black)
	}

	if !MovePiece(blackMove) {
		t.Fatal("MovePiece() rejected a valid move for the next player")
	}
	if GetCurrentTurn() != White {
		t.Fatalf("GetCurrentTurn() = %q after black move, want %q", GetCurrentTurn(), White)
	}
}

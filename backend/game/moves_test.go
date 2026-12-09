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

package game

// This script will contain the 2D array that will represent the chess board.
// It will also contain functions to manipulate the board and check for valid moves.

type PieceType string
type Color string

const (
	Pawn   PieceType = "Pawn"
	Rook   PieceType = "Rook"
	Knight PieceType = "Knight"
	Bishop PieceType = "Bishop"
	Queen  PieceType = "Queen"
	King   PieceType = "King"
)

const (
	White Color = "White"
	Black Color = "Black"
)

// A piece is defined by its type and color.
type Piece struct {
	Type  PieceType
	Color Color
}

package game

// This script will contain the 2D array that will represent the chess board.
// It will also contain functions to manipulate the board and check for valid moves.

// Initialize the board being 8x8, (64 total squares), with each square containing a pointer to a singular Piece struct.
// If the square is empty, the pointer will be nil.
var board [8][8]*Piece

func InitializeBoard() {
	board = [8][8]*Piece{}

	whiteBackRank := [8]PieceType{Rook, Knight, Bishop, Queen, King, Bishop, Knight, Rook}
	blackBackRank := [8]PieceType{Rook, Knight, Bishop, King, Queen, Bishop, Knight, Rook}

	for col := 0; col < 8; col++ {
		board[0][col] = &Piece{Type: blackBackRank[col], Color: Black}
		board[7][col] = &Piece{Type: whiteBackRank[col], Color: White}
	}

	for col := 0; col < 8; col++ {
		board[1][col] = &Piece{Type: Pawn, Color: Black}
		board[6][col] = &Piece{Type: Pawn, Color: White}
	}
}

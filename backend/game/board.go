package game

// This script will contain the 2D array that will represent the chess board.
// It will also contain functions to manipulate the board and check for valid moves.

// Initialize the board being 8x8, (64 total squares), with each square containing a pointer to a singular Piece struct.
// If the square is empty, the pointer will be nil.
var board [8][8]*Piece

func InitializeBoard() {
	board = [8][8]*Piece{}

	backRank := [8]PieceType{Rook, Knight, Bishop, Queen, King, Bishop, Knight, Rook}

	for col := 0; col < 8; col++ {
		board[0][col] = &Piece{Type: backRank[col], Color: Black}
		board[7][col] = &Piece{Type: backRank[col], Color: White}
	}

	for col := 0; col < 8; col++ {
		board[1][col] = &Piece{Type: Pawn, Color: Black}
		board[6][col] = &Piece{Type: Pawn, Color: White}
	}
}

func ValidateSquare(row, col int) bool {
	return row >= 0 && row < 8 && col >= 0 && col < 8
}

// Gets the piece at the specified row and column.
// Returns nil if the square is invalid or empty.
func GetPiece(row, col int) *Piece {
	if !ValidateSquare(row, col) {
		return nil
	}
	return board[row][col]
}

// Sets the piece at the specified row and column.
// Returns false if the square is invalid; a nil piece clears the square.
func SetPiece(row, col int, piece *Piece) bool {
	if ValidateSquare(row, col) {
		board[row][col] = piece
		return true
	}
	return false
}

// Check if a square is empty. This logic is helpful for determining valid moves and captures.
// Returns false if the square is invalid.
func IsSquareEmpty(row, col int) bool {
	return ValidateSquare(row, col) && board[row][col] == nil
}

func GetBoard() [8][8]*Piece {
	return board
}

func GetBoardForStorageInDatabase() [8][8]string {
	var storageBoard [8][8]string

	for row := 0; row < 8; row++ {
		for col := 0; col < 8; col++ {
			if !IsSquareEmpty(row, col) {
				piece := GetPiece(row, col)

				storageBoard[row][col] =
					string(piece.Color) + "_" + string(piece.Type)
			}
		}
	}

	return storageBoard
}

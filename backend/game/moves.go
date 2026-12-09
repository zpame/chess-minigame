package game

// This script will be the logic behind each piece and how it moves.

type Move struct {
	FromRow    int
	FromColumn int
	ToRow      int
	ToColumn   int
}

func ValidateMove(move Move) bool {
	if !ValidateSquare(move.FromRow, move.FromColumn) ||
		!ValidateSquare(move.ToRow, move.ToColumn) {
		return false
	}

	// Make sure there is a piece to move.
	if IsSquareEmpty(move.FromRow, move.FromColumn) {
		return false
	}

	piece := GetPiece(move.FromRow, move.FromColumn)

	// Check if the destination contains a piece.
	if !IsSquareEmpty(move.ToRow, move.ToColumn) {
		destination := GetPiece(move.ToRow, move.ToColumn)

		// Cannot capture a piece of the same color.
		if destination.Color == piece.Color {
			return false
		}

		// Cannot capture a king.
		if destination.Type == King {
			return false
		}
	}

	switch piece.Type {
	case Pawn:
		return ValidatePawnMove(move, piece)
	case Rook:
		// Implement rook movement logic here
	case Knight:
		// Implement knight movement logic here
	case Bishop:
		// Implement bishop movement logic here
	case Queen:
		// Implement queen movement logic here
	case King:
		// Implement king movement logic here
	}

	return false
}

// Checking if a pawn move is valid.
func ValidatePawnMove(move Move, piece *Piece) bool {

	direction := 0
	startingRow := 0

	if piece.Color == White {
		direction = -1
		startingRow = 6
	}

	if piece.Color == Black {
		direction = 1
		startingRow = 1
	}

	rowDifference := move.ToRow - move.FromRow
	columnDifference := move.ToColumn - move.FromColumn

	if columnDifference == 0 && rowDifference == direction {
		return IsSquareEmpty(move.ToRow, move.ToColumn)
	}

	if columnDifference == 0 &&
		rowDifference == direction*2 &&
		move.FromRow == startingRow {

		return IsSquareEmpty(move.FromRow+direction, move.FromColumn) &&
			IsSquareEmpty(move.ToRow, move.ToColumn)
	}

	if rowDifference == direction &&
		(columnDifference == -1 || columnDifference == 1) {

		return !IsSquareEmpty(move.ToRow, move.ToColumn)
	}

	return false
}

func MovePiece(move Move) bool {
	if !ValidateMove(move) {
		return false
	}

	piece := GetPiece(move.FromRow, move.FromColumn)

	SetPiece(move.ToRow, move.ToColumn, piece)

	SetPiece(move.FromRow, move.FromColumn, nil)

	return true
}

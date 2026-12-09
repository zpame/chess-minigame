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
	if piece.Color != GetCurrentTurn() {
		return false
	}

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
		return ValidateRookMove(move)
	case Knight:
		return ValidateKnightMove(move)
	case Bishop:
		return ValidateBishopMove(move)
	case Queen:
		return ValidateQueenMove(move)
	case King:
		return ValidateKingMove(move)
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
	} else if piece.Color == Black {
		direction = 1
		startingRow = 1
	} else {
		return false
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

func ValidateRookMove(move Move) bool {
	if !ValidateSquare(move.FromRow, move.FromColumn) ||
		!ValidateSquare(move.ToRow, move.ToColumn) {
		return false
	}

	if move.FromRow == move.ToRow && move.FromColumn == move.ToColumn {
		return false
	}

	if move.FromRow != move.ToRow && move.FromColumn != move.ToColumn {
		return false
	}

	return isPathClear(move)
}

func ValidateKnightMove(move Move) bool {
	if !ValidateSquare(move.FromRow, move.FromColumn) ||
		!ValidateSquare(move.ToRow, move.ToColumn) {
		return false
	}

	rowDifference := absInt(move.ToRow - move.FromRow)
	columnDifference := absInt(move.ToColumn - move.FromColumn)

	return rowDifference == 2 && columnDifference == 1 ||
		rowDifference == 1 && columnDifference == 2
}

func ValidateBishopMove(move Move) bool {
	if !ValidateSquare(move.FromRow, move.FromColumn) ||
		!ValidateSquare(move.ToRow, move.ToColumn) {
		return false
	}

	rowDifference := absInt(move.ToRow - move.FromRow)
	columnDifference := absInt(move.ToColumn - move.FromColumn)

	return rowDifference != 0 && rowDifference == columnDifference && isPathClear(move)
}

func ValidateQueenMove(move Move) bool {
	return ValidateRookMove(move) || ValidateBishopMove(move)
}

func ValidateKingMove(move Move) bool {
	if !ValidateSquare(move.FromRow, move.FromColumn) ||
		!ValidateSquare(move.ToRow, move.ToColumn) {
		return false
	}

	rowDifference := absInt(move.ToRow - move.FromRow)
	columnDifference := absInt(move.ToColumn - move.FromColumn)

	return (rowDifference != 0 || columnDifference != 0) &&
		rowDifference <= 1 && columnDifference <= 1
}

func isPathClear(move Move) bool {
	rowStep := stepToward(move.FromRow, move.ToRow)
	columnStep := stepToward(move.FromColumn, move.ToColumn)
	row := move.FromRow + rowStep
	column := move.FromColumn + columnStep

	for row != move.ToRow || column != move.ToColumn {
		if !IsSquareEmpty(row, column) {
			return false
		}
		row += rowStep
		column += columnStep
	}

	return true
}

func stepToward(from, to int) int {
	if to > from {
		return 1
	}
	if to < from {
		return -1
	}
	return 0
}

func absInt(value int) int {
	if value < 0 {
		return -value
	}
	return value
}

func MovePiece(move Move) bool {
	if !ValidateMove(move) {
		return false
	}

	piece := GetPiece(move.FromRow, move.FromColumn)

	SetPiece(move.ToRow, move.ToColumn, piece)

	SetPiece(move.FromRow, move.FromColumn, nil)
	ChangeTurn()

	return true
}

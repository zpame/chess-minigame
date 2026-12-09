package game

import "math/rand"

// This script will be the logic behind each piece and how it moves.

type Move struct {
	FromRow    int
	FromColumn int
	ToRow      int
	ToColumn   int
	Promotion  PieceType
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

	if !validPromotion(piece, move) {
		return false
	}

	var valid bool
	switch piece.Type {
	case Pawn:
		valid = ValidatePawnMove(move, piece)
	case Rook:
		valid = ValidateRookMove(move)
	case Knight:
		valid = ValidateKnightMove(move)
	case Bishop:
		valid = ValidateBishopMove(move)
	case Queen:
		valid = ValidateQueenMove(move)
	case King:
		valid = ValidateKingMove(move)
	}

	return valid && moveKeepsKingSafe(move, piece)
}

func validPromotion(piece *Piece, move Move) bool {
	promotionRow := -1
	if piece.Type == Pawn {
		if piece.Color == White {
			promotionRow = 0
		} else if piece.Color == Black {
			promotionRow = 7
		}
	}

	promotes := move.ToRow == promotionRow
	if !promotes {
		return move.Promotion == ""
	}

	switch move.Promotion {
	case "", Queen, Rook, Bishop, Knight:
		return true
	default:
		return false
	}
}

func moveKeepsKingSafe(move Move, piece *Piece) bool {
	destination := GetPiece(move.ToRow, move.ToColumn)
	enPassantCapture := piece.Type == Pawn &&
		move.FromColumn != move.ToColumn &&
		destination == nil
	capturedPawn := (*Piece)(nil)
	if enPassantCapture {
		capturedPawn = GetPiece(move.FromRow, move.ToColumn)
		SetPiece(move.FromRow, move.ToColumn, nil)
	}

	SetPiece(move.FromRow, move.FromColumn, nil)
	SetPiece(move.ToRow, move.ToColumn, piece)
	isSafe := !IsKingInCheck(piece.Color)
	SetPiece(move.ToRow, move.ToColumn, destination)
	SetPiece(move.FromRow, move.FromColumn, piece)
	if enPassantCapture {
		SetPiece(move.FromRow, move.ToColumn, capturedPawn)
	}

	return isSafe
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
		return !IsSquareEmpty(move.ToRow, move.ToColumn) || canEnPassant(move, piece)
	}

	return false
}

func canEnPassant(move Move, piece *Piece) bool {
	lastMove, exists := GetLastMove()
	if !exists ||
		lastMove.FromColumn != lastMove.ToColumn ||
		absInt(lastMove.ToRow-lastMove.FromRow) != 2 ||
		lastMove.ToRow != move.FromRow ||
		lastMove.ToColumn != move.ToColumn {
		return false
	}

	movedPawn := GetPiece(lastMove.ToRow, lastMove.ToColumn)
	if movedPawn == nil || movedPawn.Type != Pawn || movedPawn.Color == piece.Color {
		return false
	}

	startingRow := 6
	if movedPawn.Color == Black {
		startingRow = 1
	}
	return lastMove.FromRow == startingRow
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
	king := GetPiece(move.FromRow, move.FromColumn)
	if rowDifference == 0 && columnDifference == 0 ||
		rowDifference > 1 || columnDifference > 1 ||
		king == nil || king.Type != King || king.Color != GetCurrentTurn() {
		return false
	}

	SetPiece(move.FromRow, move.FromColumn, nil)
	isSafe := squareIsNotUnderAttack(move.ToRow, move.ToColumn, king.Color)
	SetPiece(move.FromRow, move.FromColumn, king)
	return isSafe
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

	if piece.Type == Pawn && move.FromColumn != move.ToColumn && IsSquareEmpty(move.ToRow, move.ToColumn) {
		SetPiece(move.FromRow, move.ToColumn, nil)
	}
	SetPiece(move.ToRow, move.ToColumn, piece)

	SetPiece(move.FromRow, move.FromColumn, nil)
	if piece.Type == Pawn && (move.ToRow == 0 || move.ToRow == 7) {
		promotion := move.Promotion
		if promotion == "" {
			promotion = Queen
		}
		piece.Type = promotion
	}
	SetLastMove(move)
	ChangeTurn()

	return true
}

func MakeRandomMove() (Move, bool) {
	type pieceMoves struct {
		moves []Move
	}

	eligiblePieces := make([]pieceMoves, 0)
	for fromRow := 0; fromRow < 8; fromRow++ {
		for fromColumn := 0; fromColumn < 8; fromColumn++ {
			piece := GetPiece(fromRow, fromColumn)
			if piece == nil || piece.Color != GetCurrentTurn() {
				continue
			}

			legalMoves := make([]Move, 0)
			for toRow := 0; toRow < 8; toRow++ {
				for toColumn := 0; toColumn < 8; toColumn++ {
					move := Move{
						FromRow:    fromRow,
						FromColumn: fromColumn,
						ToRow:      toRow,
						ToColumn:   toColumn,
					}
					if ValidateMove(move) {
						legalMoves = append(legalMoves, move)
					}
				}
			}
			if len(legalMoves) > 0 {
				eligiblePieces = append(eligiblePieces, pieceMoves{moves: legalMoves})
			}
		}
	}

	if len(eligiblePieces) == 0 {
		return Move{}, false
	}

	selectedPiece := eligiblePieces[rand.Intn(len(eligiblePieces))]
	selectedMove := selectedPiece.moves[rand.Intn(len(selectedPiece.moves))]
	if !MovePiece(selectedMove) {
		return Move{}, false
	}
	return selectedMove, true
}

func squareIsNotUnderAttack(row, col int, color Color) bool {
	if !ValidateSquare(row, col) || color != White && color != Black {
		return false
	}

	for _, square := range checkAttacks(color) {
		if square[0] == row && square[1] == col {
			return false
		}
	}
	return true
}

func IsKingInCheck(color Color) bool {
	row, column, exists := GetKingPosition(color)
	return exists && !squareIsNotUnderAttack(row, column, color)
}

func GetKingPosition(color Color) (int, int, bool) {
	for row := 0; row < 8; row++ {
		for column := 0; column < 8; column++ {
			piece := GetPiece(row, column)
			if piece != nil && piece.Type == King && piece.Color == color {
				return row, column, true
			}
		}
	}
	return 0, 0, false
}

func HasLegalMoves() bool {
	color := GetCurrentTurn()
	for fromRow := 0; fromRow < 8; fromRow++ {
		for fromColumn := 0; fromColumn < 8; fromColumn++ {
			piece := GetPiece(fromRow, fromColumn)
			if piece == nil || piece.Color != color {
				continue
			}

			for toRow := 0; toRow < 8; toRow++ {
				for toColumn := 0; toColumn < 8; toColumn++ {
					if ValidateMove(Move{
						FromRow:    fromRow,
						FromColumn: fromColumn,
						ToRow:      toRow,
						ToColumn:   toColumn,
					}) {
						return true
					}
				}
			}
		}
	}
	return false
}

func GetGameStatus() string {
	if HasLegalMoves() {
		return "ongoing"
	}
	if IsKingInCheck(GetCurrentTurn()) {
		return "checkmate"
	}
	return "stalemate"
}

func checkAttacks(color Color) [][2]int {
	var attackMap [8][8]bool
	if color != White && color != Black {
		return nil
	}

	for fromRow := 0; fromRow < 8; fromRow++ {
		for fromColumn := 0; fromColumn < 8; fromColumn++ {
			piece := GetPiece(fromRow, fromColumn)
			if piece == nil || piece.Color == color {
				continue
			}

			for row := 0; row < 8; row++ {
				for column := 0; column < 8; column++ {
					move := Move{
						FromRow:    fromRow,
						FromColumn: fromColumn,
						ToRow:      row,
						ToColumn:   column,
					}
					if pieceAttacksSquare(move, piece) {
						attackMap[row][column] = true
					}
				}
			}
		}
	}

	attackedSquares := make([][2]int, 0)
	for row := 0; row < 8; row++ {
		for column := 0; column < 8; column++ {
			if attackMap[row][column] {
				attackedSquares = append(attackedSquares, [2]int{row, column})
			}
		}
	}
	return attackedSquares
}

func pieceAttacksSquare(move Move, piece *Piece) bool {
	rowDifference := move.ToRow - move.FromRow
	columnDifference := absInt(move.ToColumn - move.FromColumn)

	switch piece.Type {
	case Pawn:
		direction := 0
		if piece.Color == White {
			direction = -1
		} else if piece.Color == Black {
			direction = 1
		}
		return direction != 0 && rowDifference == direction && columnDifference == 1
	case Rook:
		return ValidateRookMove(move)
	case Knight:
		return ValidateKnightMove(move)
	case Bishop:
		return ValidateBishopMove(move)
	case Queen:
		return ValidateQueenMove(move)
	case King:
		rowDifference = absInt(rowDifference)
		return (rowDifference != 0 || columnDifference != 0) &&
			rowDifference <= 1 && columnDifference <= 1
	default:
		return false
	}
}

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
	whiteMove := Move{FromRow: 4, FromColumn: 4, ToRow: 3, ToColumn: 6}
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

func TestCheckAttacksIncludesEmptyPawnDiagonals(t *testing.T) {
	InitializeGame()
	board = [8][8]*Piece{}
	SetPiece(3, 3, &Piece{Type: Pawn, Color: Black})

	attacks := checkAttacks(White)
	if !containsSquare(attacks, 4, 2) || !containsSquare(attacks, 4, 4) {
		t.Fatal("black pawn attacks should include both empty forward diagonals")
	}
	if containsSquare(attacks, 4, 3) {
		t.Fatal("black pawn should not attack the square directly ahead")
	}
	if squareIsNotUnderAttack(4, 4, White) {
		t.Fatal("squareIsNotUnderAttack() reported a pawn-attacked square as safe")
	}
}

func containsSquare(squares [][2]int, row, column int) bool {
	for _, square := range squares {
		if square[0] == row && square[1] == column {
			return true
		}
	}
	return false
}

func TestCheckAttacksUsesPieceMovementPatterns(t *testing.T) {
	tests := []struct {
		name       string
		piece      PieceType
		fromRow    int
		fromColumn int
		toRow      int
		toColumn   int
	}{
		{name: "knight", piece: Knight, fromRow: 4, fromColumn: 4, toRow: 2, toColumn: 5},
		{name: "bishop", piece: Bishop, fromRow: 4, fromColumn: 4, toRow: 1, toColumn: 1},
		{name: "queen", piece: Queen, fromRow: 4, fromColumn: 4, toRow: 4, toColumn: 7},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			InitializeGame()
			board = [8][8]*Piece{}
			SetPiece(test.fromRow, test.fromColumn, &Piece{Type: test.piece, Color: Black})

			attacks := checkAttacks(White)
			if !containsSquare(attacks, test.toRow, test.toColumn) {
				t.Fatalf("%s attacks did not include target square", test.name)
			}
		})
	}
}

func TestKingMoveChecksAttacksAndVacatedSource(t *testing.T) {
	type attacker struct {
		pieceType PieceType
		color     Color
		row       int
		column    int
	}

	tests := []struct {
		name        string
		attackers   []attacker
		move        Move
		wantAllowed bool
	}{
		{
			name: "rook attacks destination",
			attackers: []attacker{
				{pieceType: Rook, color: Black, row: 0, column: 4},
			},
			move: Move{FromRow: 4, FromColumn: 4, ToRow: 3, ToColumn: 4},
		},
		{
			name: "king source blocks rook line until it moves",
			attackers: []attacker{
				{pieceType: Rook, color: Black, row: 4, column: 0},
			},
			move: Move{FromRow: 4, FromColumn: 4, ToRow: 4, ToColumn: 5},
		},
		{
			name: "blocker stops rook attack",
			attackers: []attacker{
				{pieceType: Rook, color: Black, row: 0, column: 4},
				{pieceType: Pawn, color: Black, row: 2, column: 4},
			},
			move:        Move{FromRow: 4, FromColumn: 4, ToRow: 3, ToColumn: 4},
			wantAllowed: true,
		},
		{
			name: "enemy king attacks destination",
			attackers: []attacker{
				{pieceType: King, color: Black, row: 2, column: 3},
			},
			move: Move{FromRow: 4, FromColumn: 4, ToRow: 3, ToColumn: 4},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			InitializeGame()
			board = [8][8]*Piece{}
			SetPiece(4, 4, &Piece{Type: King, Color: White})
			for _, piece := range test.attackers {
				SetPiece(piece.row, piece.column, &Piece{Type: piece.pieceType, Color: piece.color})
			}

			if got := ValidateMove(test.move); got != test.wantAllowed {
				t.Errorf("ValidateMove() = %t, want %t", got, test.wantAllowed)
			}
		})
	}
}

func TestEnPassantCapture(t *testing.T) {
	InitializeGame()
	board = [8][8]*Piece{}
	SetPiece(6, 4, &Piece{Type: Pawn, Color: White})
	SetPiece(4, 3, &Piece{Type: Pawn, Color: Black})

	doublePush := Move{FromRow: 6, FromColumn: 4, ToRow: 4, ToColumn: 4}
	if !MovePiece(doublePush) {
		t.Fatal("white double-push was rejected")
	}

	enPassant := Move{FromRow: 4, FromColumn: 3, ToRow: 5, ToColumn: 4}
	if !ValidateMove(enPassant) {
		t.Fatal("valid en passant capture was rejected")
	}
	if !MovePiece(enPassant) {
		t.Fatal("valid en passant capture was not made")
	}
	if GetPiece(4, 4) != nil {
		t.Fatal("en passant did not remove the captured pawn")
	}
	if piece := GetPiece(5, 4); piece == nil || piece.Type != Pawn || piece.Color != Black {
		t.Fatal("en passant pawn did not move to the capture square")
	}
}

func TestWhiteCanCaptureEnPassant(t *testing.T) {
	InitializeGame()
	board = [8][8]*Piece{}
	SetPiece(3, 4, &Piece{Type: Pawn, Color: White})
	SetPiece(1, 3, &Piece{Type: Pawn, Color: Black})
	ChangeTurn()

	if !MovePiece(Move{FromRow: 1, FromColumn: 3, ToRow: 3, ToColumn: 3}) {
		t.Fatal("black double-push was rejected")
	}
	enPassant := Move{FromRow: 3, FromColumn: 4, ToRow: 2, ToColumn: 3}
	if !MovePiece(enPassant) {
		t.Fatal("white en passant capture was rejected")
	}
	if GetPiece(3, 3) != nil {
		t.Fatal("en passant did not remove the black pawn")
	}
	if piece := GetPiece(2, 3); piece == nil || piece.Type != Pawn || piece.Color != White {
		t.Fatal("white pawn did not move to the en passant capture square")
	}
}

func TestEnPassantExpiresAfterOneMove(t *testing.T) {
	InitializeGame()
	board = [8][8]*Piece{}
	SetPiece(6, 4, &Piece{Type: Pawn, Color: White})
	SetPiece(4, 3, &Piece{Type: Pawn, Color: Black})
	SetPiece(0, 0, &Piece{Type: Knight, Color: Black})
	SetPiece(7, 0, &Piece{Type: Rook, Color: White})

	if !MovePiece(Move{FromRow: 6, FromColumn: 4, ToRow: 4, ToColumn: 4}) {
		t.Fatal("white double-push was rejected")
	}
	if !MovePiece(Move{FromRow: 0, FromColumn: 0, ToRow: 2, ToColumn: 1}) {
		t.Fatal("black knight move was rejected")
	}
	if !MovePiece(Move{FromRow: 7, FromColumn: 0, ToRow: 6, ToColumn: 0}) {
		t.Fatal("white rook move was rejected")
	}

	if ValidateMove(Move{FromRow: 4, FromColumn: 3, ToRow: 5, ToColumn: 4}) {
		t.Fatal("en passant remained available after another move")
	}
}

func TestMakeRandomMoveUsesCurrentSide(t *testing.T) {
	InitializeGame()

	move, ok := MakeRandomMove()
	if !ok {
		t.Fatal("MakeRandomMove() found no legal move in the starting position")
	}
	piece := GetPiece(move.ToRow, move.ToColumn)
	if piece == nil || piece.Color != White {
		t.Fatal("MakeRandomMove() did not move a piece belonging to the current player")
	}
	if GetPiece(move.FromRow, move.FromColumn) != nil {
		t.Fatal("MakeRandomMove() did not clear the source square")
	}
	if GetCurrentTurn() != Black {
		t.Fatalf("GetCurrentTurn() = %q after random move, want %q", GetCurrentTurn(), Black)
	}
}

func TestMakeRandomMoveReturnsFalseWithoutLegalMoves(t *testing.T) {
	InitializeGame()
	board = [8][8]*Piece{}
	SetPiece(0, 0, &Piece{Type: Pawn, Color: White})

	if _, ok := MakeRandomMove(); ok {
		t.Fatal("MakeRandomMove() succeeded when the current player had no legal moves")
	}
}

func TestGameStatusDetectsCheckmate(t *testing.T) {
	InitializeGame()
	board = [8][8]*Piece{}
	SetPiece(0, 7, &Piece{Type: King, Color: Black})
	SetPiece(1, 6, &Piece{Type: Queen, Color: White})
	SetPiece(2, 5, &Piece{Type: King, Color: White})
	ChangeTurn()

	if !IsKingInCheck(Black) {
		t.Fatal("black king should be in check")
	}
	if status := GetGameStatus(); status != "checkmate" {
		t.Fatalf("GetGameStatus() = %q, want checkmate", status)
	}
	if row, column, exists := GetKingPosition(Black); !exists || row != 0 || column != 7 {
		t.Fatalf("GetKingPosition(Black) = (%d, %d, %t), want (0, 7, true)", row, column, exists)
	}
}

func TestGameStatusDetectsStalemate(t *testing.T) {
	InitializeGame()
	board = [8][8]*Piece{}
	SetPiece(0, 7, &Piece{Type: King, Color: Black})
	SetPiece(1, 5, &Piece{Type: King, Color: White})
	SetPiece(2, 6, &Piece{Type: Queen, Color: White})
	ChangeTurn()

	if IsKingInCheck(Black) {
		t.Fatal("black king should not be in check")
	}
	if status := GetGameStatus(); status != "stalemate" {
		t.Fatalf("GetGameStatus() = %q, want stalemate", status)
	}
}

func TestMoveCannotLeaveOwnKingInCheck(t *testing.T) {
	InitializeGame()
	board = [8][8]*Piece{}
	SetPiece(7, 4, &Piece{Type: King, Color: White})
	SetPiece(6, 4, &Piece{Type: Rook, Color: White})
	SetPiece(0, 4, &Piece{Type: Rook, Color: Black})
	SetPiece(0, 0, &Piece{Type: King, Color: Black})

	if ValidateMove(Move{FromRow: 6, FromColumn: 4, ToRow: 6, ToColumn: 3}) {
		t.Fatal("move that exposes the white king to check was accepted")
	}
}

func TestPawnPromotion(t *testing.T) {
	InitializeGame()
	board = [8][8]*Piece{}
	SetPiece(1, 0, &Piece{Type: Pawn, Color: White})

	move := Move{FromRow: 1, FromColumn: 0, ToRow: 0, ToColumn: 0, Promotion: Knight}
	if !MovePiece(move) {
		t.Fatal("valid pawn promotion was rejected")
	}
	if piece := GetPiece(0, 0); piece == nil || piece.Type != Knight || piece.Color != White {
		t.Fatal("pawn did not promote to the selected piece")
	}
}

func TestBlackPawnPromotion(t *testing.T) {
	InitializeGame()
	board = [8][8]*Piece{}
	SetPiece(6, 0, &Piece{Type: Pawn, Color: Black})
	ChangeTurn()

	if !MovePiece(Move{FromRow: 6, FromColumn: 0, ToRow: 7, ToColumn: 0, Promotion: Rook}) {
		t.Fatal("black pawn promotion was rejected")
	}
	if piece := GetPiece(7, 0); piece == nil || piece.Type != Rook || piece.Color != Black {
		t.Fatal("black pawn did not promote to the selected piece")
	}
}

func TestPawnPromotionDefaultsToQueenAndRejectsKing(t *testing.T) {
	InitializeGame()
	board = [8][8]*Piece{}
	SetPiece(1, 0, &Piece{Type: Pawn, Color: White})

	if ValidateMove(Move{FromRow: 1, FromColumn: 0, ToRow: 0, ToColumn: 0, Promotion: King}) {
		t.Fatal("pawn was allowed to promote to a king")
	}
	if !MovePiece(Move{FromRow: 1, FromColumn: 0, ToRow: 0, ToColumn: 0}) {
		t.Fatal("promotion without a chosen piece should default to queen")
	}
	if piece := GetPiece(0, 0); piece == nil || piece.Type != Queen {
		t.Fatal("pawn promotion did not default to queen")
	}
}

func TestCastlingMovesKingAndRook(t *testing.T) {
	for _, test := range []struct {
		name           string
		toColumn       int
		rookFromColumn int
		rookToColumn   int
	}{
		{name: "king side", toColumn: 6, rookFromColumn: 7, rookToColumn: 5},
		{name: "queen side", toColumn: 2, rookFromColumn: 0, rookToColumn: 3},
	} {
		t.Run(test.name, func(t *testing.T) {
			setupWhiteCastle()
			move := Move{FromRow: 7, FromColumn: 4, ToRow: 7, ToColumn: test.toColumn}
			if !ValidateMove(move) || !MovePiece(move) {
				t.Fatal("valid castle was rejected")
			}
			if piece := GetPiece(7, test.toColumn); piece == nil || piece.Type != King {
				t.Fatal("king did not move to the castling destination")
			}
			if piece := GetPiece(7, test.rookToColumn); piece == nil || piece.Type != Rook {
				t.Fatal("rook did not move next to the king")
			}
			if GetPiece(7, test.rookFromColumn) != nil {
				t.Fatal("rook's original square was not cleared")
			}
			rights := GetCastlingRights()
			if rights.WhiteKingSide || rights.WhiteQueenSide {
				t.Fatal("castling rights remained after the king castled")
			}
		})
	}
}

func TestBlackCanCastleKingSide(t *testing.T) {
	InitializeGame()
	board = [8][8]*Piece{}
	SetPiece(0, 4, &Piece{Type: King, Color: Black})
	SetPiece(0, 7, &Piece{Type: Rook, Color: Black})
	ChangeTurn()

	if !MovePiece(Move{FromRow: 0, FromColumn: 4, ToRow: 0, ToColumn: 6}) {
		t.Fatal("valid black castle was rejected")
	}
	if piece := GetPiece(0, 6); piece == nil || piece.Type != King || piece.Color != Black {
		t.Fatal("black king did not move to the castling destination")
	}
	if piece := GetPiece(0, 5); piece == nil || piece.Type != Rook || piece.Color != Black {
		t.Fatal("black rook did not move next to the king")
	}
	if rights := GetCastlingRights(); rights.BlackKingSide || rights.BlackQueenSide {
		t.Fatal("black castling rights remained after the king castled")
	}
}

func TestCastlingRejectsBlockedOrAttackedSquares(t *testing.T) {
	tests := []struct {
		name  string
		setup func()
	}{
		{
			name: "blocked path",
			setup: func() {
				SetPiece(7, 5, &Piece{Type: Knight, Color: White})
			},
		},
		{
			name: "king starts in check",
			setup: func() {
				SetPiece(0, 4, &Piece{Type: Rook, Color: Black})
			},
		},
		{
			name: "king crosses attacked square",
			setup: func() {
				SetPiece(0, 5, &Piece{Type: Rook, Color: Black})
			},
		},
		{
			name: "king ends on attacked square",
			setup: func() {
				SetPiece(0, 6, &Piece{Type: Rook, Color: Black})
			},
		},
		{
			name: "rook is missing",
			setup: func() {
				SetPiece(7, 7, nil)
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			setupWhiteCastle()
			test.setup()
			if ValidateMove(Move{FromRow: 7, FromColumn: 4, ToRow: 7, ToColumn: 6}) {
				t.Fatal("invalid castle was accepted")
			}
		})
	}
}

func TestCastlingRightsAreRevokedWhenKingOrRookMoves(t *testing.T) {
	tests := []struct {
		name     string
		fromRow  int
		fromCol  int
		toRow    int
		toCol    int
		returnTo Move
	}{
		{
			name:     "king returns to starting square",
			fromRow:  7,
			fromCol:  4,
			toRow:    6,
			toCol:    4,
			returnTo: Move{FromRow: 6, FromColumn: 4, ToRow: 7, ToColumn: 4},
		},
		{
			name:     "rook returns to starting square",
			fromRow:  7,
			fromCol:  7,
			toRow:    6,
			toCol:    7,
			returnTo: Move{FromRow: 6, FromColumn: 7, ToRow: 7, ToColumn: 7},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			setupWhiteCastle()
			if !MovePiece(Move{FromRow: test.fromRow, FromColumn: test.fromCol, ToRow: test.toRow, ToColumn: test.toCol}) {
				t.Fatal("first move was rejected")
			}
			ChangeTurn()
			if !MovePiece(test.returnTo) {
				t.Fatal("return move was rejected")
			}
			ChangeTurn()
			if ValidateMove(Move{FromRow: 7, FromColumn: 4, ToRow: 7, ToColumn: 6}) {
				t.Fatal("castling was allowed after the king or rook returned")
			}
		})
	}
}

func TestCapturingRookRevokesItsCastlingRight(t *testing.T) {
	setupWhiteCastle()
	SetPiece(6, 6, &Piece{Type: Bishop, Color: Black})
	ChangeTurn()
	if !MovePiece(Move{FromRow: 6, FromColumn: 6, ToRow: 7, ToColumn: 7}) {
		t.Fatal("capture of the corner rook was rejected")
	}
	if ValidateMove(Move{FromRow: 7, FromColumn: 4, ToRow: 7, ToColumn: 6}) {
		t.Fatal("castling remained available after its rook was captured")
	}
}

func setupWhiteCastle() {
	InitializeGame()
	board = [8][8]*Piece{}
	SetPiece(7, 4, &Piece{Type: King, Color: White})
	SetPiece(7, 0, &Piece{Type: Rook, Color: White})
	SetPiece(7, 7, &Piece{Type: Rook, Color: White})
}

package game

var (
	currentTurn    Color = White
	lastMove       Move
	hasLastMove    bool
	castlingRights = CastlingRights{
		WhiteKingSide:  true,
		WhiteQueenSide: true,
		BlackKingSide:  true,
		BlackQueenSide: true,
	}
)

type CastlingRights struct {
	WhiteKingSide  bool
	WhiteQueenSide bool
	BlackKingSide  bool
	BlackQueenSide bool
}

func InitializeGame() {
	InitializeBoard()
	currentTurn = White
	lastMove = Move{}
	hasLastMove = false
	castlingRights = CastlingRights{
		WhiteKingSide:  true,
		WhiteQueenSide: true,
		BlackKingSide:  true,
		BlackQueenSide: true,
	}
}

func GetCurrentTurn() Color {
	return currentTurn
}

func ChangeTurn() {
	if currentTurn == White {
		currentTurn = Black
	} else {
		currentTurn = White
	}
}

func GetLastMove() (Move, bool) {
	return lastMove, hasLastMove
}

func SetLastMove(move Move) {
	lastMove = move
	hasLastMove = true
}

func GetCastlingRights() CastlingRights {
	return castlingRights
}

func SetCastlingRights(rights CastlingRights) {
	castlingRights = rights
}

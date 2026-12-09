package game

var (
	currentTurn Color = White
	lastMove    Move
	hasLastMove bool
)

func InitializeGame() {
	InitializeBoard()
	currentTurn = White
	lastMove = Move{}
	hasLastMove = false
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

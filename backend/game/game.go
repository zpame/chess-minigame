package game

var currentTurn Color = White

func InitializeGame() {
	InitializeBoard()
	currentTurn = White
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

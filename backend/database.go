package main

import (
	"chess-backend/game"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"

	_ "github.com/lib/pq"
)

var (
	db             *sql.DB
	activeGameID   int
	activeGameMode = "self"
	gameStateMutex sync.Mutex
)

type squarePosition struct {
	Row    int `json:"row"`
	Column int `json:"column"`
}

type gameStateResponse struct {
	Board       [8][8]string    `json:"board"`
	CurrentTurn string          `json:"currentTurn"`
	Mode        string          `json:"mode"`
	Status      string          `json:"status"`
	InCheck     bool            `json:"inCheck"`
	CheckedKing *squarePosition `json:"checkedKing,omitempty"`
}

func initDatabase() error {
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		return errors.New("DATABASE_URL must be set")
	}

	connection, err := sql.Open("postgres", databaseURL)
	if err != nil {
		return fmt.Errorf("open postgres connection: %w", err)
	}

	if err := connection.Ping(); err != nil {
		connection.Close()
		return fmt.Errorf("connect to postgres: %w", err)
	}

	db = connection
	return nil
}

func ensureGameColumns() error {
	_, err := db.Exec(`
		ALTER TABLE games
			ADD COLUMN IF NOT EXISTS game_mode VARCHAR(10) NOT NULL DEFAULT 'self',
			ADD COLUMN IF NOT EXISTS last_move_from_row INTEGER,
			ADD COLUMN IF NOT EXISTS last_move_from_column INTEGER,
			ADD COLUMN IF NOT EXISTS last_move_to_row INTEGER,
			ADD COLUMN IF NOT EXISTS last_move_to_column INTEGER,
			ADD COLUMN IF NOT EXISTS white_king_side_castling BOOLEAN NOT NULL DEFAULT FALSE,
			ADD COLUMN IF NOT EXISTS white_queen_side_castling BOOLEAN NOT NULL DEFAULT FALSE,
			ADD COLUMN IF NOT EXISTS black_king_side_castling BOOLEAN NOT NULL DEFAULT FALSE,
			ADD COLUMN IF NOT EXISTS black_queen_side_castling BOOLEAN NOT NULL DEFAULT FALSE
	`)
	if err != nil {
		return fmt.Errorf("ensure game state columns: %w", err)
	}
	return nil
}

func loadOrCreateGame() error {
	var boardJSON string
	var currentTurn string
	var gameMode string
	var lastMoveValues [4]sql.NullInt64
	var castlingRights game.CastlingRights
	err := db.QueryRow(
		`SELECT id, array_to_json(board)::text, current_turn, game_mode,
			last_move_from_row, last_move_from_column, last_move_to_row, last_move_to_column,
			white_king_side_castling, white_queen_side_castling,
			black_king_side_castling, black_queen_side_castling
		FROM games ORDER BY id DESC LIMIT 1`,
	).Scan(
		&activeGameID,
		&boardJSON,
		&currentTurn,
		&gameMode,
		&lastMoveValues[0],
		&lastMoveValues[1],
		&lastMoveValues[2],
		&lastMoveValues[3],
		&castlingRights.WhiteKingSide,
		&castlingRights.WhiteQueenSide,
		&castlingRights.BlackKingSide,
		&castlingRights.BlackQueenSide,
	)
	if errors.Is(err, sql.ErrNoRows) {
		game.InitializeGame()
		activeGameMode = "self"
		board := game.GetBoardForStorageInDatabase()
		id, err := insertGame(board, string(game.GetCurrentTurn()), activeGameMode, game.GetCastlingRights())
		if err != nil {
			return err
		}
		activeGameID = id
		return nil
	}
	if err != nil {
		return fmt.Errorf("load latest game: %w", err)
	}

	board, err := decodeBoard(boardJSON)
	if err != nil {
		return fmt.Errorf("decode latest game board: %w", err)
	}

	activeGameMode = strings.ToLower(strings.TrimSpace(gameMode))
	if !isValidGameMode(activeGameMode) {
		return fmt.Errorf("unknown game mode %q", gameMode)
	}

	var lastMove *game.Move
	validCount := 0
	for _, value := range lastMoveValues {
		if value.Valid {
			validCount++
		}
	}
	if validCount != 0 && validCount != len(lastMoveValues) {
		return errors.New("saved last move has incomplete coordinates")
	}
	if validCount == len(lastMoveValues) {
		lastMove = &game.Move{
			FromRow:    int(lastMoveValues[0].Int64),
			FromColumn: int(lastMoveValues[1].Int64),
			ToRow:      int(lastMoveValues[2].Int64),
			ToColumn:   int(lastMoveValues[3].Int64),
		}
		if !game.ValidateSquare(lastMove.FromRow, lastMove.FromColumn) ||
			!game.ValidateSquare(lastMove.ToRow, lastMove.ToColumn) {
			return errors.New("saved last move contains invalid coordinates")
		}
	}
	return restoreGame(board, currentTurn, lastMove, castlingRights)
}

func isValidGameMode(mode string) bool {
	return mode == "self" || mode == "cpu"
}

func insertGame(board [8][8]string, currentTurn, gameMode string, castlingRights game.CastlingRights) (int, error) {
	boardExpression, args := boardArrayExpression(board)
	args = append(args, currentTurn, gameMode,
		castlingRights.WhiteKingSide, castlingRights.WhiteQueenSide,
		castlingRights.BlackKingSide, castlingRights.BlackQueenSide)

	query := fmt.Sprintf(
		`INSERT INTO games (board, current_turn, game_mode, white_king_side_castling,
			white_queen_side_castling, black_king_side_castling, black_queen_side_castling)
		VALUES (%s::text[][], $65, $66, $67, $68, $69, $70) RETURNING id`,
		boardExpression,
	)
	var id int
	if err := db.QueryRow(query, args...).Scan(&id); err != nil {
		return 0, fmt.Errorf("create game: %w", err)
	}
	return id, nil
}

func boardArrayExpression(board [8][8]string) (string, []interface{}) {
	var expression strings.Builder
	expression.WriteString("ARRAY[")
	args := make([]interface{}, 0, 64)
	placeholder := 1

	for row := 0; row < 8; row++ {
		if row > 0 {
			expression.WriteByte(',')
		}
		expression.WriteString("ARRAY[")
		for column := 0; column < 8; column++ {
			if column > 0 {
				expression.WriteByte(',')
			}
			fmt.Fprintf(&expression, "$%d::text", placeholder)
			args = append(args, board[row][column])
			placeholder++
		}
		expression.WriteByte(']')
	}
	expression.WriteByte(']')

	return expression.String(), args
}

func decodeBoard(boardJSON string) ([8][8]string, error) {
	var board [8][8]string
	var rows [][]string
	if err := json.Unmarshal([]byte(boardJSON), &rows); err != nil {
		return board, err
	}
	if len(rows) != 8 {
		return board, fmt.Errorf("expected 8 rows, got %d", len(rows))
	}

	for row := 0; row < 8; row++ {
		if len(rows[row]) != 8 {
			return board, fmt.Errorf("expected 8 squares in row %d, got %d", row, len(rows[row]))
		}
		copy(board[row][:], rows[row])
	}
	return board, nil
}

func restoreGame(board [8][8]string, currentTurn string, lastMove *game.Move, castlingRights game.CastlingRights) error {
	game.InitializeGame()
	for row := 0; row < 8; row++ {
		for column := 0; column < 8; column++ {
			game.SetPiece(row, column, nil)
			if board[row][column] == "" {
				continue
			}

			piece, err := parsePiece(board[row][column])
			if err != nil {
				return err
			}
			game.SetPiece(row, column, piece)
		}
	}

	switch strings.ToLower(currentTurn) {
	case "white":
	case "black":
		game.ChangeTurn()
	default:
		return fmt.Errorf("unknown current turn %q", currentTurn)
	}
	if lastMove != nil {
		game.SetLastMove(*lastMove)
	}
	game.SetCastlingRights(castlingRights)
	return nil
}

func parsePiece(storedPiece string) (*game.Piece, error) {
	colorName, pieceName, found := strings.Cut(storedPiece, "_")
	if !found {
		return nil, fmt.Errorf("invalid stored piece %q", storedPiece)
	}

	var color game.Color
	switch strings.ToLower(colorName) {
	case "white":
		color = game.White
	case "black":
		color = game.Black
	default:
		return nil, fmt.Errorf("invalid stored piece color %q", colorName)
	}

	var pieceType game.PieceType
	switch strings.ToLower(pieceName) {
	case "pawn":
		pieceType = game.Pawn
	case "rook":
		pieceType = game.Rook
	case "knight":
		pieceType = game.Knight
	case "bishop":
		pieceType = game.Bishop
	case "queen":
		pieceType = game.Queen
	case "king":
		pieceType = game.King
	default:
		return nil, fmt.Errorf("invalid stored piece type %q", pieceName)
	}

	return &game.Piece{Type: pieceType, Color: color}, nil
}

func saveActiveBoard(board [8][8]string, currentTurn game.Color) error {
	boardExpression, args := boardArrayExpression(board)
	var lastMoveValues [4]interface{}
	if lastMove, exists := game.GetLastMove(); exists {
		lastMoveValues = [4]interface{}{
			lastMove.FromRow,
			lastMove.FromColumn,
			lastMove.ToRow,
			lastMove.ToColumn,
		}
	}
	args = append(args, string(currentTurn), activeGameMode, game.GetGameStatus())
	args = append(args, lastMoveValues[:]...)
	castlingRights := game.GetCastlingRights()
	args = append(args, castlingRights.WhiteKingSide, castlingRights.WhiteQueenSide,
		castlingRights.BlackKingSide, castlingRights.BlackQueenSide)
	args = append(args, activeGameID)

	query := fmt.Sprintf(
		`UPDATE games SET board = %s::text[][], current_turn = $65, game_mode = $66,
			status = $67, last_move_from_row = $68, last_move_from_column = $69,
			last_move_to_row = $70, last_move_to_column = $71,
			white_king_side_castling = $72, white_queen_side_castling = $73,
			black_king_side_castling = $74, black_queen_side_castling = $75,
			updated_at = CURRENT_TIMESTAMP WHERE id = $76`,
		boardExpression,
	)
	result, err := db.Exec(query, args...)
	if err != nil {
		return fmt.Errorf("save game board: %w", err)
	}
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("check saved game update: %w", err)
	}
	if rowsAffected != 1 {
		return fmt.Errorf("expected to update one game row, updated %d", rowsAffected)
	}
	return nil
}

func GetBoardHandler(w http.ResponseWriter, r *http.Request) {
	gameStateMutex.Lock()
	defer gameStateMutex.Unlock()

	var boardJSON string
	err := db.QueryRowContext(
		r.Context(),
		"SELECT array_to_json(board)::text FROM games WHERE id = $1",
		activeGameID,
	).Scan(&boardJSON)
	if errors.Is(err, sql.ErrNoRows) {
		http.Error(w, "no saved board found", http.StatusNotFound)
		return
	}
	if err != nil {
		log.Printf("read board from postgres: %v", err)
		http.Error(w, "failed to read board", http.StatusInternalServerError)
		return
	}

	board, err := decodeBoard(boardJSON)
	if err != nil {
		log.Printf("decode saved board from postgres: %v", err)
		http.Error(w, "saved board has invalid data", http.StatusInternalServerError)
		return
	}

	writeGameState(w, board)
}

func GetAvailableMovesHandler(w http.ResponseWriter, r *http.Request) {
	row, rowErr := strconv.Atoi(r.URL.Query().Get("row"))
	column, columnErr := strconv.Atoi(r.URL.Query().Get("column"))
	if rowErr != nil || columnErr != nil || !game.ValidateSquare(row, column) {
		http.Error(w, "invalid source square", http.StatusBadRequest)
		return
	}

	gameStateMutex.Lock()
	defer gameStateMutex.Unlock()

	moves := make([]squarePosition, 0)
	if game.GetGameStatus() != "ongoing" ||
		activeGameMode == "cpu" && game.GetCurrentTurn() == game.Black {
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(moves); err != nil {
			log.Printf("write available moves response: %v", err)
		}
		return
	}
	for toRow := 0; toRow < 8; toRow++ {
		for toColumn := 0; toColumn < 8; toColumn++ {
			move := game.Move{
				FromRow:    row,
				FromColumn: column,
				ToRow:      toRow,
				ToColumn:   toColumn,
			}
			if game.ValidateMove(move) {
				moves = append(moves, squarePosition{Row: toRow, Column: toColumn})
			}
		}
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(moves); err != nil {
		log.Printf("write available moves response: %v", err)
	}
}

func MoveHandler(w http.ResponseWriter, r *http.Request) {
	var request struct {
		FromRow    int    `json:"fromRow"`
		FromColumn int    `json:"fromColumn"`
		ToRow      int    `json:"toRow"`
		ToColumn   int    `json:"toColumn"`
		Promotion  string `json:"promotion"`
	}
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&request); err != nil {
		http.Error(w, "invalid move request", http.StatusBadRequest)
		return
	}

	promotion, err := parsePromotion(request.Promotion)
	if err != nil {
		http.Error(w, "promotion must be queen, rook, bishop, or knight", http.StatusBadRequest)
		return
	}

	move := game.Move{
		FromRow:    request.FromRow,
		FromColumn: request.FromColumn,
		ToRow:      request.ToRow,
		ToColumn:   request.ToColumn,
		Promotion:  promotion,
	}

	gameStateMutex.Lock()
	defer gameStateMutex.Unlock()

	previousBoard := game.GetBoardForStorageInDatabase()
	previousTurn := game.GetCurrentTurn()
	previousLastMove, hadPreviousLastMove := game.GetLastMove()
	previousCastlingRights := game.GetCastlingRights()
	if game.GetGameStatus() != "ongoing" {
		http.Error(w, "game is over", http.StatusConflict)
		return
	}
	if activeGameMode == "cpu" && previousTurn != game.White {
		http.Error(w, "waiting for cpu move", http.StatusBadRequest)
		return
	}
	if !game.MovePiece(move) {
		http.Error(w, "illegal move", http.StatusBadRequest)
		return
	}

	board := game.GetBoardForStorageInDatabase()
	currentTurn := game.GetCurrentTurn()
	if err := saveActiveBoard(board, currentTurn); err != nil {
		var previousMove *game.Move
		if hadPreviousLastMove {
			previousMove = &previousLastMove
		}
		if restoreErr := restoreGame(previousBoard, string(previousTurn), previousMove, previousCastlingRights); restoreErr != nil {
			log.Printf("restore game after failed save: %v", restoreErr)
		}
		log.Printf("save move to postgres: %v", err)
		http.Error(w, "failed to save move", http.StatusInternalServerError)
		return
	}

	writeGameState(w, board)
}

func writeGameState(w http.ResponseWriter, board [8][8]string) {
	inCheck := game.IsKingInCheck(game.GetCurrentTurn())
	var checkedKing *squarePosition
	if inCheck {
		if row, column, exists := game.GetKingPosition(game.GetCurrentTurn()); exists {
			checkedKing = &squarePosition{Row: row, Column: column}
		}
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(gameStateResponse{
		Board:       board,
		CurrentTurn: strings.ToLower(string(game.GetCurrentTurn())),
		Mode:        activeGameMode,
		Status:      game.GetGameStatus(),
		InCheck:     inCheck,
		CheckedKing: checkedKing,
	}); err != nil {
		log.Printf("write game state response: %v", err)
	}
}

func parsePromotion(promotion string) (game.PieceType, error) {
	switch strings.ToLower(strings.TrimSpace(promotion)) {
	case "":
		return "", nil
	case "queen":
		return game.Queen, nil
	case "rook":
		return game.Rook, nil
	case "bishop":
		return game.Bishop, nil
	case "knight":
		return game.Knight, nil
	default:
		return "", fmt.Errorf("invalid promotion piece %q", promotion)
	}
}

func NewGameHandler(w http.ResponseWriter, r *http.Request) {
	var request struct {
		Mode string `json:"mode"`
	}
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&request); err != nil {
		http.Error(w, "invalid new-game request", http.StatusBadRequest)
		return
	}

	mode := strings.ToLower(strings.TrimSpace(request.Mode))
	if !isValidGameMode(mode) {
		http.Error(w, "mode must be self or cpu", http.StatusBadRequest)
		return
	}

	gameStateMutex.Lock()
	defer gameStateMutex.Unlock()

	previousBoard := game.GetBoardForStorageInDatabase()
	previousTurn := game.GetCurrentTurn()
	previousLastMove, hadPreviousLastMove := game.GetLastMove()
	previousCastlingRights := game.GetCastlingRights()
	previousMode := activeGameMode

	game.InitializeGame()
	board := game.GetBoardForStorageInDatabase()
	id, err := insertGame(board, string(game.GetCurrentTurn()), mode, game.GetCastlingRights())
	if err != nil {
		var previousMove *game.Move
		if hadPreviousLastMove {
			previousMove = &previousLastMove
		}
		if restoreErr := restoreGame(previousBoard, string(previousTurn), previousMove, previousCastlingRights); restoreErr != nil {
			log.Printf("restore game after failed new-game request: %v", restoreErr)
		}
		activeGameMode = previousMode
		log.Printf("create new game: %v", err)
		http.Error(w, "failed to create new game", http.StatusInternalServerError)
		return
	}

	activeGameID = id
	activeGameMode = mode
	writeGameState(w, board)
}

func CPUMoveHandler(w http.ResponseWriter, r *http.Request) {
	gameStateMutex.Lock()
	defer gameStateMutex.Unlock()

	if activeGameMode != "cpu" ||
		game.GetCurrentTurn() != game.Black ||
		game.GetGameStatus() != "ongoing" {
		http.Error(w, "cpu is not expected to move", http.StatusBadRequest)
		return
	}

	previousBoard := game.GetBoardForStorageInDatabase()
	previousTurn := game.GetCurrentTurn()
	previousLastMove, hadPreviousLastMove := game.GetLastMove()
	previousCastlingRights := game.GetCastlingRights()
	if _, ok := game.MakeRandomMove(); !ok {
		http.Error(w, "cpu has no legal moves", http.StatusConflict)
		return
	}

	board := game.GetBoardForStorageInDatabase()
	if err := saveActiveBoard(board, game.GetCurrentTurn()); err != nil {
		var previousMove *game.Move
		if hadPreviousLastMove {
			previousMove = &previousLastMove
		}
		if restoreErr := restoreGame(previousBoard, string(previousTurn), previousMove, previousCastlingRights); restoreErr != nil {
			log.Printf("restore game after failed cpu move save: %v", restoreErr)
		}
		log.Printf("save cpu move to postgres: %v", err)
		http.Error(w, "failed to save cpu move", http.StatusInternalServerError)
		return
	}

	writeGameState(w, board)
}

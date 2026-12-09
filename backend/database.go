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
	gameStateMutex sync.Mutex
)

type squarePosition struct {
	Row    int `json:"row"`
	Column int `json:"column"`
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

func loadOrCreateGame() error {
	var boardJSON string
	var currentTurn string
	err := db.QueryRow(
		"SELECT id, array_to_json(board)::text, current_turn FROM games ORDER BY id DESC LIMIT 1",
	).Scan(&activeGameID, &boardJSON, &currentTurn)
	if errors.Is(err, sql.ErrNoRows) {
		game.InitializeGame()
		board := game.GetBoardForStorageInDatabase()
		id, err := insertGame(board, string(game.GetCurrentTurn()))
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
	return restoreGame(board, currentTurn)
}

func insertGame(board [8][8]string, currentTurn string) (int, error) {
	boardExpression, args := boardArrayExpression(board)
	args = append(args, currentTurn)

	query := fmt.Sprintf(
		"INSERT INTO games (board, current_turn) VALUES (%s::text[][], $65) RETURNING id",
		boardExpression,
	)
	var id int
	if err := db.QueryRow(query, args...).Scan(&id); err != nil {
		return 0, fmt.Errorf("create initial game: %w", err)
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

func restoreGame(board [8][8]string, currentTurn string) error {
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
		return nil
	case "black":
		game.ChangeTurn()
		return nil
	default:
		return fmt.Errorf("unknown current turn %q", currentTurn)
	}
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
	args = append(args, string(currentTurn), activeGameID)

	query := fmt.Sprintf(
		"UPDATE games SET board = %s::text[][], current_turn = $65, updated_at = CURRENT_TIMESTAMP WHERE id = $66",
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

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(board); err != nil {
		log.Printf("write board response: %v", err)
	}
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
		FromRow    int `json:"fromRow"`
		FromColumn int `json:"fromColumn"`
		ToRow      int `json:"toRow"`
		ToColumn   int `json:"toColumn"`
	}
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&request); err != nil {
		http.Error(w, "invalid move request", http.StatusBadRequest)
		return
	}

	move := game.Move{
		FromRow:    request.FromRow,
		FromColumn: request.FromColumn,
		ToRow:      request.ToRow,
		ToColumn:   request.ToColumn,
	}

	gameStateMutex.Lock()
	defer gameStateMutex.Unlock()

	previousBoard := game.GetBoardForStorageInDatabase()
	previousTurn := game.GetCurrentTurn()
	if !game.MovePiece(move) {
		http.Error(w, "illegal move", http.StatusBadRequest)
		return
	}

	board := game.GetBoardForStorageInDatabase()
	currentTurn := game.GetCurrentTurn()
	if err := saveActiveBoard(board, currentTurn); err != nil {
		if restoreErr := restoreGame(previousBoard, string(previousTurn)); restoreErr != nil {
			log.Printf("restore game after failed save: %v", restoreErr)
		}
		log.Printf("save move to postgres: %v", err)
		http.Error(w, "failed to save move", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(board); err != nil {
		log.Printf("write move response: %v", err)
	}
}

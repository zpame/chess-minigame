package game

// This script will contain the 2D array that will represent the chess board.
// It will also contain functions to manipulate the board and check for valid moves.

// Initialize the board being 8x8, (64 total squares), with each square containing a pointer to a singular Piece struct.
// If the square is empty, the pointer will be nil.
var board [8][8]*Piece

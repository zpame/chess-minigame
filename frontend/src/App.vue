<script setup>
import { onMounted, ref } from 'vue'
import BlackBishop from '../../sprites/BlackBishop.png'
import BlackKing from '../../sprites/BlackKing.png'
import BlackKnight from '../../sprites/BlackKnight.png'
import BlackPawn from '../../sprites/BlackPawn.png'
import BlackQueen from '../../sprites/BlackQueen.png'
import BlackRook from '../../sprites/BlackRook.png'
import WhiteBishop from '../../sprites/WhiteBishop.png'
import WhiteKing from '../../sprites/WhiteKing.png'
import WhiteKnight from '../../sprites/WhiteKnight.png'
import WhitePawn from '../../sprites/WhitePawn.png'
import WhiteQueen from '../../sprites/WhiteQueen.png'
import WhiteRook from '../../sprites/WhiteRook.png'

const pieceImages = {
  BlackBishop,
  BlackKing,
  BlackKnight,
  BlackPawn,
  BlackQueen,
  BlackRook,
  WhiteBishop,
  WhiteKing,
  WhiteKnight,
  WhitePawn,
  WhiteQueen,
  WhiteRook,
}

const board = ref(Array.from({ length: 8 }, () => Array(8).fill(null)))
const loadError = ref('')
const selectedSquare = ref(null)
const availableMoves = ref([])

const squares = Array.from({ length: 64 }, (_, index) => {
  const row = Math.floor(index / 8)
  const column = index % 8

  return {
    row,
    column,
    label: `${String.fromCharCode(97 + column)}${8 - row}`,
  }
})

function decodeBoard(savedBoard) {
  if (
    !Array.isArray(savedBoard) ||
    savedBoard.length !== 8 ||
    savedBoard.some((row) => !Array.isArray(row) || row.length !== 8)
  ) {
    throw new Error('The saved board must contain 8 rows of 8 squares')
  }

  return savedBoard.map((row) =>
    row.map((piece) => {
      if (piece === '' || piece === null) {
        return null
      }
      if (typeof piece !== 'string') {
        throw new Error('The saved board contains an invalid piece')
      }

      const imageName = piece.replace('_', '')
      if (!Object.prototype.hasOwnProperty.call(pieceImages, imageName)) {
        throw new Error(`Unknown piece in saved board: ${piece}`)
      }
      return imageName
    }),
  )
}

function isSelected(square) {
  return (
    selectedSquare.value?.row === square.row &&
    selectedSquare.value?.column === square.column
  )
}

function isAvailableMove(square) {
  return availableMoves.value.some(
    (move) => move.row === square.row && move.column === square.column,
  )
}

function isCaptureMove(square) {
  return isAvailableMove(square) && board.value[square.row][square.column] !== null
}

async function loadBoard() {
  const response = await fetch('/api/board')
  if (!response.ok) {
    throw new Error(`Board request failed (${response.status})`)
  }

  board.value = decodeBoard(await response.json())
  loadError.value = ''
}

async function selectSquare(square) {
  const response = await fetch(`/api/moves?row=${square.row}&column=${square.column}`)
  if (!response.ok) {
    throw new Error(`Available-moves request failed (${response.status})`)
  }

  const moves = await response.json()
  if (
    !Array.isArray(moves) ||
    moves.some(
      (move) =>
        !Number.isInteger(move.row) ||
        !Number.isInteger(move.column) ||
        move.row < 0 ||
        move.row > 7 ||
        move.column < 0 ||
        move.column > 7,
    )
  ) {
    throw new Error('The server returned invalid available moves')
  }
  if (moves.length === 0) {
    return
  }

  selectedSquare.value = { row: square.row, column: square.column }
  availableMoves.value = moves
  loadError.value = ''
}

async function makeMove(square) {
  const from = selectedSquare.value
  if (!from) {
    return
  }

  const response = await fetch('/api/move', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({
      fromRow: from.row,
      fromColumn: from.column,
      toRow: square.row,
      toColumn: square.column,
    }),
  })

  if (response.status === 400) {
    return
  }
  if (!response.ok) {
    throw new Error(`Move request failed (${response.status})`)
  }

  board.value = decodeBoard(await response.json())
  selectedSquare.value = null
  availableMoves.value = []
  loadError.value = ''
}

async function handleSquareClick(square) {
  try {
    if (isAvailableMove(square)) {
      await makeMove(square)
      return
    }

    if (!board.value[square.row][square.column]) {
      return
    }
    await selectSquare(square)
  } catch (error) {
    loadError.value =
      error instanceof Error ? `Unable to complete move: ${error.message}` : 'Unable to complete move'
  }
}

onMounted(() => {
  loadBoard().catch((error) => {
    loadError.value =
      error instanceof Error ? `Unable to load board: ${error.message}` : 'Unable to load board'
  })
})
</script>

<template>
  <main class="board-page">
    <p v-if="loadError" class="load-error" role="alert">{{ loadError }}</p>
    <div class="board" role="grid" aria-label="Chessboard viewed from White's side">
      <button
        v-for="square in squares"
        :key="square.label"
        type="button"
        class="square"
        :class="[
          (square.row + square.column) % 2 === 0 ? 'dark-square' : 'light-square',
          {
            'selected-square': isSelected(square),
            'available-square': isAvailableMove(square),
            'capture-square': isCaptureMove(square),
          },
        ]"
        role="gridcell"
        :aria-label="square.label"
        :aria-selected="isSelected(square)"
        @click="handleSquareClick(square)"
      >
        <img
          v-if="board[square.row][square.column]"
          class="piece-image"
          :class="{ 'rook-piece': board[square.row][square.column].endsWith('Rook') }"
          :src="pieceImages[board[square.row][square.column]]"
          :alt="board[square.row][square.column]"
        />
        <span v-if="isAvailableMove(square)" class="move-marker" aria-hidden="true"></span>
      </button>
    </div>
  </main>
</template>

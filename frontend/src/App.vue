<script setup>
import { ref } from 'vue'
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
const currentTurn = ref('white')
const gameMode = ref('self')
const gameStatus = ref('ongoing')
const inCheck = ref(false)
const checkedKing = ref(null)
const pendingPromotion = ref(null)
const showMenu = ref(true)
const isBusy = ref(false)
const promotionPieces = ['Queen', 'Rook', 'Bishop', 'Knight']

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

function applyGameState(state) {
  if (
    !state ||
    !['white', 'black'].includes(state.currentTurn) ||
    !['self', 'cpu'].includes(state.mode) ||
    !['ongoing', 'checkmate', 'stalemate'].includes(state.status) ||
    typeof state.inCheck !== 'boolean'
  ) {
    throw new Error('The server returned an invalid game state')
  }
  if (
    state.checkedKing &&
    (!Number.isInteger(state.checkedKing.row) ||
      !Number.isInteger(state.checkedKing.column) ||
      state.checkedKing.row < 0 ||
      state.checkedKing.row > 7 ||
      state.checkedKing.column < 0 ||
      state.checkedKing.column > 7)
  ) {
    throw new Error('The server returned an invalid checked-king square')
  }

  board.value = decodeBoard(state.board)
  currentTurn.value = state.currentTurn
  gameMode.value = state.mode
  gameStatus.value = state.status
  inCheck.value = state.inCheck
  checkedKing.value = state.checkedKing ?? null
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

function isCheckedKing(square) {
  return (
    inCheck.value &&
    checkedKing.value?.row === square.row &&
    checkedKing.value?.column === square.column
  )
}

function promotionImage(piece) {
  const from = selectedSquare.value
  const color = board.value[from.row][from.column].startsWith('White') ? 'White' : 'Black'
  return pieceImages[`${color}${piece}`]
}

async function startGame(mode) {
  isBusy.value = true
  loadError.value = ''
  try {
    const response = await fetch('/api/new-game', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ mode }),
    })
    if (!response.ok) {
      throw new Error(`New-game request failed (${response.status})`)
    }

    applyGameState(await response.json())
    selectedSquare.value = null
    availableMoves.value = []
    showMenu.value = false
  } catch (error) {
    loadError.value =
      error instanceof Error ? `Unable to start game: ${error.message}` : 'Unable to start game'
  } finally {
    isBusy.value = false
  }
}

async function continueGame() {
  isBusy.value = true
  loadError.value = ''
  try {
    const response = await fetch('/api/board')
    if (!response.ok) {
      throw new Error(`Saved-game request failed (${response.status})`)
    }

    applyGameState(await response.json())
    selectedSquare.value = null
    availableMoves.value = []
    showMenu.value = false
  } catch (error) {
    loadError.value =
      error instanceof Error ? `Unable to continue game: ${error.message}` : 'Unable to continue game'
  } finally {
    isBusy.value = false
  }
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
  selectedSquare.value = { row: square.row, column: square.column }
  availableMoves.value = moves
  loadError.value = ''
}

async function makeMove(square, promotion = '') {
  const from = selectedSquare.value
  if (!from) {
    return
  }

  isBusy.value = true
  try {
    const response = await fetch('/api/move', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({
        fromRow: from.row,
        fromColumn: from.column,
        toRow: square.row,
        toColumn: square.column,
        promotion,
      }),
    })

    if (response.status === 400) {
      return
    }
    if (!response.ok) {
      throw new Error(`Move request failed (${response.status})`)
    }

    applyGameState(await response.json())
    selectedSquare.value = null
    availableMoves.value = []
    pendingPromotion.value = null
    loadError.value = ''

    if (
      gameStatus.value === 'ongoing' &&
      gameMode.value === 'cpu' &&
      currentTurn.value === 'black'
    ) {
      const cpuResponse = await fetch('/api/cpu-move', { method: 'POST' })
      if (!cpuResponse.ok) {
        throw new Error(`CPU move request failed (${cpuResponse.status})`)
      }
      applyGameState(await cpuResponse.json())
    }
  } finally {
    isBusy.value = false
  }
}

async function choosePromotion(piece) {
  if (!pendingPromotion.value) {
    return
  }

  try {
    await makeMove(pendingPromotion.value, piece)
  } catch (error) {
    loadError.value =
      error instanceof Error ? `Unable to complete move: ${error.message}` : 'Unable to complete move'
  }
}

async function handleSquareClick(square) {
  if (isBusy.value || showMenu.value || gameStatus.value !== 'ongoing' || pendingPromotion.value) {
    return
  }

  try {
    if (isAvailableMove(square)) {
      const from = selectedSquare.value
      const selectedPiece = board.value[from.row][from.column]
      if (selectedPiece.endsWith('Pawn') && (square.row === 0 || square.row === 7)) {
        pendingPromotion.value = { row: square.row, column: square.column }
        return
      }
      await makeMove(square)
      return
    }

    if (
      !board.value[square.row][square.column] ||
      (gameMode.value === 'cpu' && currentTurn.value === 'black')
    ) {
      return
    }
    await selectSquare(square)
  } catch (error) {
    loadError.value =
      error instanceof Error ? `Unable to complete move: ${error.message}` : 'Unable to complete move'
  }
}
</script>

<template>
  <main class="board-page">
    <section v-if="showMenu" class="main-menu" aria-labelledby="menu-title">
      <h1 id="menu-title">Chess</h1>
      <button type="button" :disabled="isBusy" @click="startGame('self')">
        Play yourself
      </button>
      <button type="button" :disabled="isBusy" @click="startGame('cpu')">
        Play CPU
      </button>
      <button type="button" :disabled="isBusy" @click="continueGame">
        Continue saved game
      </button>
    </section>
    <template v-else>
      <header class="game-controls">
        <p v-if="gameStatus === 'ongoing'">
          {{ currentTurn === 'white' ? 'White' : 'Black' }} to move<span v-if="gameMode === 'cpu' && currentTurn === 'black'"> (CPU)</span>
        </p>
        <p v-else-if="gameStatus === 'checkmate'" class="game-result" role="status">
          Checkmate! {{ currentTurn === 'white' ? 'Black' : 'White' }} wins. Game over.
        </p>
        <p v-else class="game-result" role="status">Stalemate! Draw. Game over.</p>
        <button type="button" :disabled="isBusy" @click="showMenu = true">
          New game
        </button>
      </header>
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
              'check-square': isCheckedKing(square),
            },
          ]"
          role="gridcell"
          :aria-label="square.label"
          :aria-selected="isSelected(square)"
          :disabled="isBusy || gameStatus !== 'ongoing' || Boolean(pendingPromotion)"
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
    </template>
    <div v-if="pendingPromotion" class="promotion-overlay">
      <section
        class="promotion-dialog"
        role="dialog"
        aria-modal="true"
        aria-labelledby="promotion-title"
      >
        <h2 id="promotion-title">Choose a promotion</h2>
        <div class="promotion-options">
          <button
            v-for="piece in promotionPieces"
            :key="piece"
            type="button"
            :disabled="isBusy"
            @click="choosePromotion(piece)"
          >
            <img :src="promotionImage(piece)" :alt="piece" />
            <span>{{ piece }}</span>
          </button>
        </div>
        <button type="button" :disabled="isBusy" @click="pendingPromotion = null">
          Cancel
        </button>
      </section>
    </div>
    <p v-if="loadError" class="load-error" role="alert">{{ loadError }}</p>
  </main>
</template>

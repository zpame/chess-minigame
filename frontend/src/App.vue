<script setup>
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

const backRank = ['Rook', 'Knight', 'Bishop', 'Queen', 'King', 'Bishop', 'Knight', 'Rook']

const squares = Array.from({ length: 64 }, (_, index) => {
  const row = Math.floor(index / 8)
  const column = index % 8
  let piece = null

  if (row === 0) {
    piece = `Black${backRank[column]}`
  } else if (row === 1) {
    piece = 'BlackPawn'
  } else if (row === 6) {
    piece = 'WhitePawn'
  } else if (row === 7) {
    piece = `White${backRank[column]}`
  }

  return {
    row,
    column,
    label: `${String.fromCharCode(97 + column)}${8 - row}`,
    piece,
  }
})
</script>

<template>
  <main class="board-page">
    <div class="board" role="grid" aria-label="Chessboard viewed from White's side">
      <div
        v-for="square in squares"
        :key="square.label"
        class="square"
        :class="(square.row + square.column) % 2 === 0 ? 'dark-square' : 'light-square'"
        role="gridcell"
        :aria-label="square.label"
      >
        <img
          v-if="square.piece"
          class="piece-image"
          :class="{ 'rook-piece': square.piece.endsWith('Rook') }"
          :src="pieceImages[square.piece]"
          :alt="square.piece"
        />
      </div>
    </div>
  </main>
</template>

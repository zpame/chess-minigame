# Chess Minigame

## Backend

Apply `db/initalization.sql` to your PostgreSQL database, set `DATABASE_URL` to its connection string, then run `go run .` from `backend`. The main menu starts a self-play or CPU game through `POST /api/new-game`; the CPU plays Black and selects a random legal move through `POST /api/cpu-move`. The backend serves the saved game state at `GET /api/board`, calculates legal destinations through `GET /api/moves?row={row}&column={column}`, and validates submitted moves through `POST /api/move`. The backend enforces king safety, reports checkmate and stalemate, and supports en passant and pawn promotion. Game mode and the last move are stored with the board so en passant remains valid after a backend restart. If the `games` table is empty, the backend inserts a starting board using `GetBoardForStorageInDatabase`.

The Vite development server proxies `/api` requests to `http://127.0.0.1:8080`.

## Docker

Run `docker compose up --build` from the project root. Compose starts three containers: PostgreSQL, the Go backend, and the Vite frontend. On a fresh database volume, Postgres creates the schema from `db/initalization.sql`. Open `http://localhost:5173` to use the app.

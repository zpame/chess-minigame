# Chess Minigame

## Backend

Apply `db/initalization.sql` to your PostgreSQL database, set `DATABASE_URL` to its connection string, then run `go run .` from `backend`. The backend serves the saved board at `GET /api/board`, calculates legal destinations through `GET /api/moves?row={row}&column={column}`, and validates submitted moves through `POST /api/move`. If the `games` table is empty, it inserts a starting board using `GetBoardForStorageInDatabase`.

The Vite development server proxies `/api` requests to `http://127.0.0.1:8080`.

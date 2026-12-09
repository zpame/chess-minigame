# Chess Minigame
## Docker

On a new computer, install and start Docker Desktop (or Docker Engine with the Compose v2 plugin), then open a terminal in the project root and run:

```powershell
docker compose up --build
```

That is the only project setup command needed. Compose builds and starts the three containers: PostgreSQL, the Go backend, and the Vite frontend.

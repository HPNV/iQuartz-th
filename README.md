# StockFlow

Small inventory and sales app. Products with stock, stock adjustments, sales orders that take stock
out and give it back when cancelled. Go + Postgres backend, React (Vite) frontend, both runnable
with one docker compose command.

```
backend/            Go API (routing -> delivery -> service -> repository)
backend/migration/  SQL migrations + seed data, applied by the API on startup
frontend/           React + TypeScript SPA
docker-compose.yml  db + api + frontend
```

## Run everything with docker

    docker compose up -d --build

Then open http://localhost:5173
The API is on http://localhost:3000
Postgres on localhost:5433

On the first start the backend applies the migrations in `backend/migration`, so tables and seed
data (14 products, 2 orders) are created by itself. Nothing else to run.

Useful commands:

    docker compose ps                 # what is running, health included
    docker compose logs -f backend    # API logs
    docker compose down               # stop, keep the database
    docker compose down -v            # stop and wipe the database, next start re-seeds

The SPA and the API share one API key. It defaults to `dev-api`; change it for both at once:

    API_KEY=my-key docker compose up -d --build

(PowerShell: set `$env:API_KEY="my-key"` first.)

## Run it without docker

Start a Postgres first. Easiest is the db container only:

    docker compose up -d db

Backend:

    cd backend
    cp .env.example .env          # adjust the password/port if your Postgres differs
    go run .

Frontend:

    cd frontend
    cp .env.example .env.local    # set VITE_API_KEY to the backend API_KEY
    npm install
    npm run dev

Vite proxies `/api` to `VITE_PROXY_TARGET` (defaults to http://localhost:3000), so there is no CORS
setup needed in development.

## Tests

Backend:

    cd backend && go test ./... -race

Frontend:

    cd frontend && npm test     # 39 tests
    cd frontend && npm run lint
    cd frontend && npm run build

Time spent: 8 - 10

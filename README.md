# ⚔️ Duel World

An official Yu-Gi-Oh! idle auto-duel TCG with a real-money trading marketplace.
Built on **Go + Unity**, with real card data from [YGOProDeck API](https://db.ygoprodeck.com/api/v7/).

## Stack

| Layer | Technology |
|---|---|
| Game Client | Unity (C#) — iOS, Android, Windows, macOS |
| Backend API | Go + Fiber |
| Database | PostgreSQL 16 |
| Cache | Redis 7 |
| Queue | RabbitMQ 3 |
| Card Database | YGOProDeck API v7 (14,709+ cards) |
| Payments | Stripe |
| Hosting | Railway |
| CDN | Cloudflare R2 |

## Quick Start (Backend)

```bash
# 1. Start local services
docker-compose up -d

# 2. Copy env
cp .env.example .env
# Edit .env and set JWT_SECRET

# 3. Install Go deps and run
cd backend
go mod tidy
go run cmd/server/main.go
```

## Project Structure

```
duel-world/
├── backend/                # Go API server
│   ├── cmd/server/         # Entry point (main.go)
│   ├── internal/
│   │   ├── auth/           # JWT auth + 2-account enforcement
│   │   ├── account/        # Player profile + wallet
│   │   ├── cards/          # Card system + YGOProDeck sync
│   │   ├── farming/        # Idle farming engine
│   │   ├── market/         # Player market
│   │   └── trade/          # Direct trades
│   ├── pkg/
│   │   ├── config/         # Env config
│   │   └── middleware/     # JWT auth middleware
│   └── migrations/         # PostgreSQL SQL migrations
└── unity-client/
    └── Assets/Scripts/     # Unity C# game client
```

## API Endpoints (v1)

### Auth
- `POST /api/v1/auth/register`
- `POST /api/v1/auth/login`

### Cards
- `GET /api/v1/cards` — list cards (filter: archetype, attribute, type)
- `GET /api/v1/cards/:id`
- `GET /api/v1/me/cards` — player's collection

### Farming
- `GET  /api/v1/zones`
- `POST /api/v1/farm/start`
- `POST /api/v1/farm/collect`
- `GET  /api/v1/farm/status`

### Market
- `GET    /api/v1/market`
- `POST   /api/v1/market`
- `POST   /api/v1/market/:id/buy`

### Trade
- `POST /api/v1/trades`
- `PUT  /api/v1/trades/:id/confirm`

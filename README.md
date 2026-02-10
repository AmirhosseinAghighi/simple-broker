# Online Stock Brokerage System

A high-performance, microservices-based online stock brokerage platform with gRPC, Message Broker (NATS), private blockchain ledger simulation, and real-time notifications.

## Monorepo Structure

```
/server     - Go microservices (API Gateway, User, Order, Matching Engine, Blockchain, Notification)
/client     - React + Tailwind + Redux frontend (gRPC-Web, WebSockets)
/proto      - Shared Protobuf definitions
docker-compose.yml
```

## Architecture

- **Internal sync:** gRPC (service-to-service)
- **Internal async:** NATS Message Broker (e.g. OrderMatched → Blockchain & Notification)
- **Frontend:** HTTP API via Gateway + WebSockets (live trade feed)
- **Auth:** Mock EIP-4361 (Sign-In with Ethereum), JWT

## Development

```bash
# Lint (run manually or via pre-commit)
make lint

# Backend tests (matching engine, ledger, order validation, user/JWT, notify hub)
make test

# Install pre-commit hook (runs make lint before each commit; blocks commit on failure)
make install-hooks
```

## Quick Start

**Recommended: run the full backend with Docker** so all services (including the Matching Engine) run and the Order service can reach it.

```bash
# 1. Start all backend services (NATS, Postgres, Gateway, User, Order, Matching Engine, Blockchain, Notification)
docker-compose up -d

# 2. Client (proxies to http://localhost:8080)
cd client && npm install && npm run dev
# Open http://localhost:5173 → Connect Wallet (mock) → place orders
```

**If you run without Docker**, the error `dial tcp [::1]:50053: connection refused` means the **Matching Engine** is not running. The Order service calls it at `localhost:50053`. Either:

- **Option A** – Start NATS, then run all backend services in one go:
  ```bash
  docker run -d -p 4222:4222 -p 8222:8222 nats:2-alpine
  chmod +x scripts/run-all-backend.sh && ./scripts/run-all-backend.sh
  ```
  (Gateway runs in foreground; other services in background. Stop with Ctrl+C then `./scripts/stop-backend.sh`.)

- **Option B** – Run each service in a separate terminal (see `make run-backend` for the exact commands). **Start the Matching Engine first** (`PORT=50053 go run ./cmd/matching`) so the Order service can connect to it.

## Services

| Service           | Role                                      |
|------------------|-------------------------------------------|
| API Gateway      | HTTP reverse proxy (auth, order, orderbook, chain, ws) |
| User Service     | CRUD, Mock EIP-4361, JWT                  |
| Order Service    | Validate & store orders                   |
| Matching Engine  | Price-Time priority matching, publish events |
| Blockchain       | Consume matches, write JSON ledger        |
| Notification     | Consume events, push via WebSockets      |

## Docs

- `/docs/postmortems` - Incident postmortem templates (service disruption, predictor failure, engine lag)

## License

University project — Software Engineering 2.

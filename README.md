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

# Install pre-commit hook (runs make lint before each commit; blocks commit on failure)
make install-hooks
```

## Quick Start

```bash
# Generate proto stubs (from repo root)
make proto

# Run all services
docker-compose up -d

# Client dev (proxies API to http://localhost:8080)
cd client && npm install && npm run dev
```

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

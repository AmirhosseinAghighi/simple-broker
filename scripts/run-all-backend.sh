#!/usr/bin/env bash
# Run all backend services locally.
# Requires: Go, NATS on 4222. Start NATS first: docker run -d -p 4222:4222 -p 8222:8222 nats:2-alpine
# Usage: from repo root, chmod +x scripts/run-all-backend.sh && ./scripts/run-all-backend.sh

set -e
cd "$(dirname "$0")/.."
ROOT="$(pwd)"
SERVER_DIR="$ROOT/server"
DATA_DIR="$ROOT/server/data"
mkdir -p "$DATA_DIR"

export NATS_URL="${NATS_URL:-nats://localhost:4222}"

echo "Building server..."
(cd server && go build -o /dev/null ./cmd/... 2>/dev/null) || true

echo "Starting services (logs: user.log, matching.log, ... in repo root)..."
cd "$SERVER_DIR"

PORT=50051 go run ./cmd/user > "$ROOT/user.log" 2>&1 &
echo $! > "$ROOT/.pid-user"
sleep 0.3
PORT=50053 go run ./cmd/matching > "$ROOT/matching.log" 2>&1 &
echo $! > "$ROOT/.pid-matching"
sleep 0.3
PORT=50054 NATS_URL="$NATS_URL" LEDGER_PATH="$DATA_DIR/ledger.json" go run ./cmd/blockchain > "$ROOT/blockchain.log" 2>&1 &
echo $! > "$ROOT/.pid-blockchain"
WS_PORT=8081 NATS_URL="$NATS_URL" go run ./cmd/notification > "$ROOT/notification.log" 2>&1 &
echo $! > "$ROOT/.pid-notification"
PORT=50052 NATS_URL="$NATS_URL" MATCHING_ENGINE_URL="http://localhost:50053" go run ./cmd/order > "$ROOT/order.log" 2>&1 &
echo $! > "$ROOT/.pid-order"
sleep 0.5
echo "Matching engine on 50053, Order service on 50052. Starting API Gateway on 8080 (foreground)..."
PORT=8080 USER_SERVICE_ADDR=localhost:50051 ORDER_SERVICE_ADDR=localhost:50052 MATCHING_ENGINE_ADDR=localhost:50053 BLOCKCHAIN_SERVICE_ADDR=localhost:50054 NOTIFICATION_SERVICE_ADDR=localhost:8081 go run ./cmd/apigateway
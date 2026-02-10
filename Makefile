.PHONY: proto docker-up docker-down lint install-hooks test run-backend

# Generate Go from protos. Requires: protoc, protoc-gen-go, protoc-gen-go-grpc
# go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
# go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
proto:
	@echo "Generating from proto..."
	@mkdir -p proto/gen/go
	@if command -v protoc >/dev/null 2>&1; then \
		protoc -I proto \
			--go_out=proto --go_opt=module=github.com/stock-brokerage/proto \
			--go-grpc_out=proto --go-grpc_opt=module=github.com/stock-brokerage/proto \
			proto/*.proto; \
		echo "Generated in proto/gen/go/"; \
	else \
		echo "Install protoc and: go install google.golang.org/protobuf/cmd/protoc-gen-go@latest google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest"; \
	fi

docker-up:
	docker-compose up -d

docker-down:
	docker-compose down

# Lint: run before commit; fails if checks don't pass.
lint:
	@echo "Running lint..."
	@cd server && go vet ./...
	@echo "Lint OK."

# Run all tests.
test:
	@echo "Running tests..."
	@cd server && go test ./... -count=1
	@echo "Tests OK."

# Install git pre-commit hook that runs make lint (blocks commit on failure).
install-hooks:
	@mkdir -p .git/hooks
	@cp scripts/pre-commit .git/hooks/pre-commit
	@chmod +x .git/hooks/pre-commit
	@echo "Pre-commit hook installed. Commits will run 'make lint' first."

# Run all backend services locally (requires NATS on 4222). Run each in a separate terminal from repo root:
# (Or use: docker-compose up -d)
run-backend:
	@echo "Run these in separate terminals (from repo root), or use: make docker-up"
	@echo "  cd server && PORT=50051 go run ./cmd/user"
	@echo "  cd server && PORT=50052 NATS_URL=nats://localhost:4222 MATCHING_ENGINE_URL=http://localhost:50053 go run ./cmd/order"
	@echo "  cd server && PORT=50053 go run ./cmd/matching"
	@echo "  cd server && PORT=50054 NATS_URL=nats://localhost:4222 LEDGER_PATH=./data/ledger.json go run ./cmd/blockchain"
	@echo "  cd server && WS_PORT=8081 NATS_URL=nats://localhost:4222 go run ./cmd/notification"
	@echo "  cd server && PORT=8080 USER_SERVICE_ADDR=localhost:50051 ORDER_SERVICE_ADDR=localhost:50052 MATCHING_ENGINE_ADDR=localhost:50053 BLOCKCHAIN_SERVICE_ADDR=localhost:50054 NOTIFICATION_SERVICE_ADDR=localhost:8081 go run ./cmd/apigateway"

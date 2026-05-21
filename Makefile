.PHONY: compose-up compose-down migrate sqlc openapi build test lint backend-test

compose-up:
	docker compose up --build -d

compose-down:
	docker compose down

compose-local:
	docker compose -f docker-compose.yml -f compose.local.yml up --build -d

migrate:
	cd backend && go run ./cmd/migrate up

migrate-down:
	cd backend && go run ./cmd/migrate down

sqlc:
	cd backend && sqlc generate

openapi:
	cd backend && go generate ./api/...

build:
	docker compose build

test:
	cd backend && go test ./...

lint:
	cd backend && golangci-lint run ./... 2>/dev/null || true
	cd web && pnpm lint 2>/dev/null || true

backend-test:
	cd backend && go test -count=1 ./...

web-dev:
	cd web && pnpm dev

backend-dev:
	cd backend && air

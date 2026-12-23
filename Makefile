.PHONY: help dev-up dev-down run web build lint test check

DB := postgres://sangam:sangam@localhost:25432/sangam_dev

help: ## List the targets
	@grep -hE '^[a-z-]+:.*##' $(MAKEFILE_LIST) | awk -F ':.*## ' '{printf "%-10s %s\n", $$1, $$2}'

dev-up: ## Start and seed the throwaway ClickHouse, Kafka, S3 and Postgres
	docker compose -f dev/compose.yaml up -d --wait
	./dev/seed.sh

dev-down: ## Remove the throwaway stack and its data
	docker compose -f dev/compose.yaml down -v

run: ## Run the server on http://localhost:8088
	go run ./cmd/sangam -db $(DB)

web: ## Run the UI with hot reload, against the server from `make run`
	cd web && npm run dev

build: ## Build the UI and the single binary into bin/
	cd web && npm ci && npm run build
	CGO_ENABLED=0 go build -trimpath -ldflags '-s -w' -o bin/sangam ./cmd/sangam

lint: ## Check formatting, vet and types
	@test -z "$$(gofmt -l cmd internal web/*.go)" || (gofmt -l cmd internal web/*.go; exit 1)
	go vet ./...
	cd web && npm run check

test: ## Run the tests. Needs `make dev-up`
	go test -race ./...
	cd web && npm test

check: ## Everything CI runs, in parallel
	@$(MAKE) -j2 lint test

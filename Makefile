# Sangam — root Makefile
#
# Conventions:
#   - Every developer-facing target is documented with a `## …` comment
#     (extracted by `make help`).
#   - Tool versions are pinned here so `go run @VERSION` is reproducible and
#     does not pollute backend/go.mod with code-gen tool dependencies.
#   - Targets are POSIX-portable; no GNU-only extensions.

SHELL := /usr/bin/env bash
.SHELLFLAGS := -eu -o pipefail -c
.DEFAULT_GOAL := help

# --- Tool versions (single place to bump) -------------------------------------

GOLANGCI_VERSION   ?= v2.1.6
OAPI_CODEGEN_VER   ?= v2.4.1
SQLC_VERSION       ?= v1.27.0
MIGRATE_VERSION    ?= v4.18.1

GOLANGCI_RUN := go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@$(GOLANGCI_VERSION)
OAPI_RUN     := go run github.com/oapi-codegen/oapi-codegen/v2/cmd/oapi-codegen@$(OAPI_CODEGEN_VER)
SQLC_RUN     := go run github.com/sqlc-dev/sqlc/cmd/sqlc@$(SQLC_VERSION)

# --- Build metadata stamped into the binary -----------------------------------

VERSION   ?= $(shell git describe --tags --dirty --always 2>/dev/null || echo "dev")
BUILD_SHA ?= $(shell git rev-parse --short HEAD 2>/dev/null || echo "unknown")
BUILD_DATE := $(shell date -u +%Y-%m-%dT%H:%M:%SZ)

LDFLAGS := -s -w \
	-X github.com/sangam/sangam/backend/internal/version.Version=$(VERSION) \
	-X github.com/sangam/sangam/backend/internal/version.BuildSHA=$(BUILD_SHA) \
	-X github.com/sangam/sangam/backend/internal/version.BuildDate=$(BUILD_DATE)

# --- Discovery / help ---------------------------------------------------------

.PHONY: help
help: ## Show this help.
	@awk 'BEGIN {FS = ":.*?## "; printf "Sangam — make targets\n\n"} \
		/^[a-zA-Z0-9_.-]+:.*?## / { printf "  \033[36m%-22s\033[0m %s\n", $$1, $$2 } \
		/^##@/ { printf "\n\033[1m%s\033[0m\n", substr($$0, 5) }' $(MAKEFILE_LIST)

##@ Development

.PHONY: dev
dev: ## Run the backend with live reload (requires air on PATH).
	cd backend && air

.PHONY: web-dev
web-dev: ## Run the web dev server (Vite on :5173, proxies /api to :8080).
	cd web && pnpm dev

##@ Build

.PHONY: build
build: build-backend build-web ## Build backend binaries and web bundle.

.PHONY: build-backend
build-backend: ## Compile sangam-server and sangam-migrate.
	cd backend && CGO_ENABLED=0 go build -trimpath -ldflags "$(LDFLAGS)" -o bin/sangam-server ./cmd/server
	cd backend && CGO_ENABLED=0 go build -trimpath -ldflags "$(LDFLAGS)" -o bin/sangam-migrate ./cmd/migrate

.PHONY: build-web
build-web: ## Build the production web bundle.
	cd web && if command -v pnpm >/dev/null 2>&1; then pnpm install --frozen-lockfile && pnpm build; else npm install && npm run build; fi

##@ Quality gates

.PHONY: lint
lint: lint-backend lint-web ## Run all linters.

.PHONY: lint-backend
lint-backend: ## golangci-lint over the backend (pinned version via go run).
	cd backend && $(GOLANGCI_RUN) run ./...

.PHONY: lint-web
lint-web: ## ESLint over the web tree.
	cd web && pnpm install --frozen-lockfile && pnpm lint

.PHONY: fmt
fmt: ## Format Go code (gofumpt via golangci-lint --fix).
	cd backend && $(GOLANGCI_RUN) run --fix ./...

.PHONY: vet
vet: ## go vet over the backend (cheap pre-PR check).
	cd backend && go vet ./...

.PHONY: tidy
tidy: ## Run go mod tidy + go mod vendor for the backend.
	cd backend && go mod tidy && go mod vendor

##@ Tests

.PHONY: test
test: test-backend test-web ## Run unit tests for backend and web.

.PHONY: test-backend
test-backend: ## Unit tests with race detector enabled.
	cd backend && go test -race -count=1 ./...

.PHONY: test-integration
test-integration: ## testcontainers-driven integration suite (requires Docker).
	cd backend && go test -race -count=1 -tags=integration -timeout=10m ./...

.PHONY: test-web
test-web: ## Vitest suite.
	cd web && pnpm install --frozen-lockfile && pnpm test --run

.PHONY: test-e2e
test-e2e: ## Playwright smoke (requires full compose up).
	cd web && pnpm install --frozen-lockfile && pnpm exec playwright test

.PHONY: cover
cover: ## Backend coverage report; opens coverage.html.
	cd backend && go test -race -count=1 -coverprofile=coverage.out ./...
	cd backend && go tool cover -html=coverage.out -o coverage.html
	@echo "open backend/coverage.html"

##@ Codegen

.PHONY: api
api: ## Regenerate Go server stubs + TS client from openapi.yaml.
	cd backend && $(OAPI_RUN) -config api/oapi-server.yaml api/openapi.yaml
	cd backend && $(OAPI_RUN) -config api/oapi-types.yaml  api/openapi.yaml
	cd web && pnpm install --frozen-lockfile && pnpm gen:api

.PHONY: sqlc
sqlc: ## Regenerate sqlc query bindings.
	cd backend && $(SQLC_RUN) generate

.PHONY: gen
gen: api sqlc ## Run all code generators.

##@ Database

.PHONY: migrate-up
migrate-up: ## Apply all pending migrations against $$SANGAM_DB_URL.
	cd backend && go run ./cmd/migrate up

.PHONY: migrate-down
migrate-down: ## Roll back one migration (dev only).
	cd backend && go run ./cmd/migrate down

.PHONY: migrate-status
migrate-status: ## Show current vs target migration version.
	cd backend && go run ./cmd/migrate status

##@ Docker Compose

.PHONY: compose-up
compose-up: build-web ## Bring up the full stack (postgres + temporal + backend + web).
	docker compose up --build -d

.PHONY: compose-up-dev
compose-up-dev: ## Same as compose-up but with the `dev` profile (adds temporal-web).
	docker compose --profile dev up --build -d

.PHONY: compose-down
compose-down: ## Stop and remove containers.
	docker compose down

.PHONY: compose-logs
compose-logs: ## Tail backend logs.
	docker compose logs -f backend

.PHONY: compose-ps
compose-ps: ## List compose services and their state.
	docker compose ps

##@ Maintenance

.PHONY: clean
clean: ## Remove build artefacts.
	rm -rf backend/bin backend/tmp backend/coverage.out backend/coverage.html
	rm -rf web/dist web/node_modules/.vite

.PHONY: verify
verify: lint vet test ## Pre-PR gate: lint + vet + unit tests.

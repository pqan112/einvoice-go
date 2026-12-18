# einvoice-go: one entry point for everything project-related. Run `make help`.
# Works with GNU make on Windows (winget install ezwinports.make). Recipes use only go/podman/powershell,
# so they run the same under cmd.exe or Git Bash.

PORTS ?= 8080 8081 8082 8083
INVOICE := ./services/invoice/cmd/invoice
BFF     := ./services/bff/cmd/bff
PRODUCT := ./services/product/cmd/product
# Not USER: that name is an env var on Windows and Linux.
USERSVC := ./services/user/cmd/user
COMPOSE := podman compose -f docker-compose.provider.yml
# Version pinned here; first build takes several minutes, later runs use the build cache.
SQLC    := go run github.com/sqlc-dev/sqlc/cmd/sqlc@v1.31.1

comma := ,

.DEFAULT_GOAL := help
.PHONY: help doctor build vet lint fmt check tidy bins dev run-invoice run-bff run-product run-user run-all up down ps logs psql db-init sqlc kill stop hooks

help:
	@$(info Usage: make target)
	@$(info )
	@$(info Quality)
	@$(info   build         go build all packages)
	@$(info   vet           go vet)
	@$(info   lint          golangci-lint run)
	@$(info   fmt           golangci-lint fmt$(comma) gofumpt and goimports in place)
	@$(info   check         build + vet + lint$(comma) run before every commit)
	@$(info   tidy          go mod tidy)
	@$(info Run)
	@$(info   dev           invoice with hot reload$(comma) go tool air)
	@$(info   run-invoice   go run invoice$(comma) port 8081)
	@$(info   run-bff       go run bff$(comma) port 8080)
	@$(info   run-product   go run product$(comma) port 8082)
	@$(info   run-user      go run user$(comma) port 8083)
	@$(info   run-all       run invoice$(comma) bff$(comma) product and user together with colored logs$(comma) Ctrl+C stops all)
	@$(info   bins          build bin/invoice.exe$(comma) bin/bff.exe$(comma) bin/product.exe and bin/user.exe)
	@$(info Infra)
	@$(info   up            provider compose up -d)
	@$(info   down          provider compose down$(comma) volumes kept)
	@$(info   ps            provider compose ps)
	@$(info   logs          provider compose logs -f --tail=100)
	@$(info   psql          psql shell in the postgres container)
	@$(info   db-init       create the user role and database on an existing postgres volume)
	@$(info   sqlc          regenerate services/product and services/user internal/db from SQL)
	@$(info Stop)
	@$(info   kill          stop whatever listens on PORTS$(comma) default 8080 8081 8082 8083)
	@$(info   stop          kill + down)
	@$(info Setup)
	@$(info   doctor        check go/make/lint/podman/uv/memorygraph/graphify/hooks are installed)
	@$(info   hooks         git config core.hooksPath .githooks)
	@:

build:
	go build ./...

vet:
	go vet ./...

lint:
	golangci-lint run

fmt:
	golangci-lint fmt

check: build vet lint

tidy:
	go mod tidy

dev:
	go tool air

run-invoice:
	go run $(INVOICE)

run-bff:
	go run $(BFF)

run-product:
	go run $(PRODUCT)

run-user:
	go run $(USERSVC)

# scripts/run-all.ps1 runs `make -j4`: the four targets run at the same time (without -j make would wait for invoice to exit before bff).
run-all:
	powershell -NoProfile -ExecutionPolicy Bypass -File scripts/run-all.ps1

bins:
	go build -o bin/invoice.exe $(INVOICE)
	go build -o bin/bff.exe $(BFF)
	go build -o bin/product.exe $(PRODUCT)
	go build -o bin/user.exe $(USERSVC)

up:
	$(COMPOSE) up -d

down:
	$(COMPOSE) down

ps:
	$(COMPOSE) ps

logs:
	$(COMPOSE) logs -f --tail=100

psql:
	$(COMPOSE) exec postgres psql -U postgres -d einvoice

# Runs the init SQL again on an existing volume (initdb only runs on an empty one). Idempotent; uses the file mounted in the container.
db-init:
	$(COMPOSE) exec postgres psql -v ON_ERROR_STOP=1 -U postgres -d postgres -f /docker-entrypoint-initdb.d/01-databases.sql

sqlc:
	$(SQLC) generate -f services/product/sqlc.yaml
	$(SQLC) generate -f services/user/sqlc.yaml

# Kill by listening port, never by image name: a name match could also kill an air session you want to keep.
kill:
	powershell -NoProfile -ExecutionPolicy Bypass -File scripts/kill-ports.ps1 $(PORTS)

stop: kill down

doctor:
	powershell -NoProfile -ExecutionPolicy Bypass -File scripts/doctor.ps1

hooks:
	git config core.hooksPath .githooks

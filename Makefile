# einvoice-go: one entry point for everything project-related. Run `make help`.
# Works with GNU make on Windows (winget install ezwinports.make). Recipes use only go/docker/powershell,
# so they run the same under cmd.exe or Git Bash.

PORTS ?= 8080 8081
INVOICE := ./services/invoice/cmd/invoice
BFF     := ./services/bff/cmd/bff
COMPOSE := docker compose -f docker-compose.provider.yml

comma := ,

.DEFAULT_GOAL := help
.PHONY: help doctor build vet lint fmt check tidy bins dev run-invoice run-bff run-all up down ps logs kill stop hooks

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
	@$(info   run-all       run invoice and bff together with colored logs$(comma) Ctrl+C stops both)
	@$(info   bins          build bin/invoice.exe and bin/bff.exe)
	@$(info Infra)
	@$(info   up            provider compose up -d)
	@$(info   down          provider compose down$(comma) volumes kept)
	@$(info   ps            provider compose ps)
	@$(info   logs          provider compose logs -f --tail=100)
	@$(info Stop)
	@$(info   kill          stop whatever listens on PORTS$(comma) default 8080 8081)
	@$(info   stop          kill + down)
	@$(info Setup)
	@$(info   doctor        check go/make/lint/docker/uv/memorygraph/graphify/hooks are installed)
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

# -j2 runs the two targets at the same time (without it make would wait for invoice to exit before bff).
run-all:
	powershell -NoProfile -ExecutionPolicy Bypass -File scripts/run-all.ps1

bins:
	go build -o bin/invoice.exe $(INVOICE)
	go build -o bin/bff.exe $(BFF)

up:
	$(COMPOSE) up -d

down:
	$(COMPOSE) down

ps:
	$(COMPOSE) ps

logs:
	$(COMPOSE) logs -f --tail=100

# Kill by listening port, never by image name: a name match could also kill an air session you want to keep.
kill:
	powershell -NoProfile -ExecutionPolicy Bypass -File scripts/kill-ports.ps1 $(PORTS)

stop: kill down

doctor:
	powershell -NoProfile -ExecutionPolicy Bypass -File scripts/doctor.ps1

hooks:
	git config core.hooksPath .githooks

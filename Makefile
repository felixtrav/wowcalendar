# WoW Calendar developer tasks. Run `make help` for a list.

SHELL      := bash
.SHELLFLAGS := -eu -o pipefail -c
GO         ?= go
# Go packages, excluding any Go sources shipped inside web/node_modules.
PKGS            = $(shell $(GO) list ./... | grep -v /node_modules/)
NPM        ?= npm
VERSION    ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
IMAGE      ?= ghcr.io/felixtrav/wowcalendar
PLATFORMS  ?= linux/amd64,linux/arm64
LDFLAGS    := -s -w -X main.version=$(VERSION)

STATICCHECK := honnef.co/go/tools/cmd/staticcheck@v0.8.2
GOVULNCHECK := golang.org/x/vuln/cmd/govulncheck@v1.9.0

# `make dev` settings. The mock Discord signs in test users; the Vite dev
# server (5173) proxies /api, /auth to the Go server (8080).
DEV_DATA         ?= $(CURDIR)/data/dev-wow
MOCKDISCORD_URL  ?= http://localhost:9999
DEV_CLIENT_ID    ?= wowcal
DEV_SECRET       ?= wowcal-dev-secret
DEV_SERVER_TZ    ?= America/Los_Angeles
# The mock's Alice, so that someone can give the others their roles.
DEV_ADMIN        ?= 300000000000000001

.PHONY: help dev build web go test test-all-dbs lint vuln image clean web-placeholder

help: ## Show this help
	@grep -E '^[a-zA-Z_-]+:.*?## ' $(MAKEFILE_LIST) | awk 'BEGIN{FS=":.*?## "}{printf "  \033[36m%-14s\033[0m %s\n",$$1,$$2}'

web/node_modules: web/package-lock.json
	cd web && $(NPM) ci
	@touch $@

# web/embed.go embeds web/dist, so Go builds need at least a placeholder.
web-placeholder:
	@mkdir -p web/dist
	@[ -f web/dist/index.html ] || echo '<!doctype html><title>WoW Calendar</title>' > web/dist/index.html

dev: web/node_modules web-placeholder ## Run mock Discord + Go server + Vite with hot reload
	@mkdir -p $(DEV_DATA)
	@trap 'kill 0' EXIT INT TERM; \
	MOCKDISCORD_CLIENT_ID=$(DEV_CLIENT_ID) MOCKDISCORD_CLIENT_SECRET=$(DEV_SECRET) \
	MOCKDISCORD_INTERACTIONS_URL=http://localhost:5173/api/discord/interactions \
	MOCKDISCORD_MESSAGES=$(DEV_DATA)/mock-discord.json $(GO) run ./cmd/mockdiscord & \
	APP_URL=http://localhost:5173 DATA_DIR=$(DEV_DATA) LOG_FORMAT=text LOG_LEVEL=debug \
	DISCORD_URL=$(MOCKDISCORD_URL) DISCORD_CLIENT_ID=$(DEV_CLIENT_ID) DISCORD_CLIENT_SECRET=$(DEV_SECRET) \
	DISCORD_GUILD_ID=100000000000000001 DISCORD_INVITE_URL=https://discord.gg/example \
	DISCORD_ADMIN_USERS=$(DEV_ADMIN) DISCORD_BOT_TOKEN=mock-bot \
	SERVER_TIME_ZONE=$(DEV_SERVER_TZ) \
	BLIZZARD_URL=$(MOCKDISCORD_URL)/bnet BLIZZARD_CLIENT_ID=$(DEV_CLIENT_ID) BLIZZARD_CLIENT_SECRET=$(DEV_SECRET) \
	$(GO) run ./cmd/wowcal serve & \
	(cd web && $(NPM) run dev -- --host 0.0.0.0) & \
	wait

build: web go ## Build the web app, then the Go binary into bin/wowcal

web: web/node_modules
	cd web && $(NPM) run build

go:
	CGO_ENABLED=0 $(GO) build -trimpath -ldflags "$(LDFLAGS)" -o bin/wowcal ./cmd/wowcal

test: web-placeholder ## Go tests on SQLite (plus web unit tests if node_modules exist)
	$(GO) test -race -count=1 $(PKGS)
	@if [ -d web/node_modules ]; then cd web && $(NPM) test; fi

test-all-dbs: web-placeholder ## Go tests on SQLite, PostgreSQL and MySQL (needs Docker for testcontainers)
	WOWCAL_TEST_DB=sqlite   $(GO) test -count=1 $(PKGS)
	WOWCAL_TEST_DB=postgres $(GO) test -count=1 $(PKGS)
	WOWCAL_TEST_DB=mysql    $(GO) test -count=1 $(PKGS)

lint: web-placeholder ## gofmt, go vet, staticcheck, eslint and tsc
	@out=$$(gofmt -l $$(git ls-files '*.go' 2>/dev/null || find . -name '*.go' -not -path './web/*')); \
	  if [ -n "$$out" ]; then echo "gofmt needed:"; echo "$$out"; exit 1; fi
	$(GO) vet $(PKGS)
	$(GO) run $(STATICCHECK) $(PKGS)
	@if [ -d web/node_modules ]; then cd web && $(NPM) run lint && $(NPM) run typecheck; fi

vuln: web-placeholder ## govulncheck and npm audit
	$(GO) run $(GOVULNCHECK) $(PKGS)
	cd web && $(NPM) audit --audit-level=moderate

image: ## Build the multi-arch container image (docker buildx; add PUSH=1 to push)
	docker buildx build -f deploy/Dockerfile --platform $(PLATFORMS) \
	  --build-arg VERSION=$(VERSION) -t $(IMAGE):$(VERSION) \
	  $(if $(PUSH),--push,) .

clean: ## Remove build output
	rm -rf bin web/dist

# All targets run inside Docker. No Go, Node or Python is needed on the host.

MILO_UID := $(shell id -u)
MILO_GID := $(shell id -g)
export MILO_UID MILO_GID

COMPOSE := docker compose -f deploy/docker-compose.yml
GO      := $(COMPOSE) run --rm go
NODE    := $(COMPOSE) run --rm node
PKGS    := ./cmd/... ./internal/... ./web/... ./systemd/...
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
LDFLAGS := -s -w -X main.version=$(VERSION)

.PHONY: help test test-race test-update vet web-deps web-build build-arm64 build-armv7 build-amd64 dev dev-fresh web-dev shell clean

help:
	@echo "make test         run go vet + go test in Docker"
	@echo "make test-race    run go test -race in Docker (CGO on, needs gcc from the golang image)"
	@echo "make test-update  run the device updater shell test (deploy/pi/milo-update_test.sh) in Docker"
	@echo "make build-arm64  build the Astro UI, then dist/milo-linux-arm64 (CGO off)"
	@echo "make build-armv7 same, for 32-bit Raspberry Pi OS (dist/milo-linux-armv7)"
	@echo "make build-amd64  same, for an x86_64 mini-PC (dist/milo-linux-amd64)"
	@echo "make dev          run Milo with mocked hardware on http://localhost:8080"
	@echo "make dev-fresh    like dev, but DELETES the dev data volume and skips the demo: first-run onboarding"
	@echo "make web-dev      run the Astro dev server on http://localhost:4321"
	@echo "make shell        open a shell in the Go container"

vet:
	$(GO) go vet $(PKGS)

test: vet
	$(GO) go test -count=1 $(PKGS)

# The race detector needs CGO, which the dev image turns off by default.
test-race:
	$(GO) env CGO_ENABLED=1 go test -race -count=1 $(PKGS)

# The updater runs as root on devices; its test stubs curl and needs no network or root.
test-update:
	$(GO) sh deploy/pi/milo-update_test.sh

web-deps:
	$(NODE) pnpm install --frozen-lockfile

web-build: web-deps
	$(NODE) pnpm run build

build-arm64: web-build
	mkdir -p dist
	$(GO) env GOOS=linux GOARCH=arm64 CGO_ENABLED=0 \
		go build -trimpath -ldflags "$(LDFLAGS)" -o dist/milo-linux-arm64 ./cmd/milo

build-armv7: web-build
	mkdir -p dist
	$(GO) env GOOS=linux GOARCH=arm GOARM=7 CGO_ENABLED=0 \
		go build -trimpath -ldflags "$(LDFLAGS)" -o dist/milo-linux-armv7 ./cmd/milo

build-amd64: web-build
	mkdir -p dist
	$(GO) env GOOS=linux GOARCH=amd64 CGO_ENABLED=0 \
		go build -trimpath -ldflags "$(LDFLAGS)" -o dist/milo-linux-amd64 ./cmd/milo

dev: web-build
	$(COMPOSE) up --build dev

# Wipes the dev database (volume milo_devdata) and starts without demo data.
dev-fresh: web-build
	$(COMPOSE) down
	-docker volume rm milo_devdata
	MILO_DEV_SEED=0 $(COMPOSE) up --build dev

web-dev: web-deps
	$(COMPOSE) up --build dev web-dev

shell:
	$(COMPOSE) run --rm go bash

clean:
	rm -rf dist web/admin/dist/* web/admin/.astro
	touch web/admin/dist/.gitkeep

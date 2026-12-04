# Zen Drift — Python backend, Go realtime gateway, JavaScript game.
GO ?= go
PY ?= python3

.PHONY: help build run dev test test-go test-py test-js fmt docker clean

help: ## show the targets
	@grep -E '^[a-z-]+:.*?##' $(MAKEFILE_LIST) | sed 's/:.*##/ —/'

build: ## compile the Go realtime gateway
	$(GO) build -trimpath -ldflags="-s -w" -o zendrift-realtime ./realtime

run: build ## run both services locally (backend :8000, gateway :8001)
	@echo "backend http://localhost:8000 · gateway ws://localhost:8001/ws"
	@(WS_PUBLIC_URL=ws://localhost:8001/ws PORT=8000 $(PY) backend/main.py & \
	  PORT=8001 ./zendrift-realtime & wait)

dev: run ## alias for run

test: test-go test-py test-js ## every suite

test-go: ## gateway: codec, handshake, hub, protocol
	$(GO) test ./realtime/...

test-py: ## backend: routes, validation, limits, static files
	cd backend && $(PY) -m pytest -q

test-js: ## game engine
	node --test test/

fmt:
	$(GO) fmt ./realtime/...

docker: ## whole stack with one origin (Caddy)
	docker compose up --build

clean:
	rm -f zendrift-realtime

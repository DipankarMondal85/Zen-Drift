# Zen Drift — the server is Go, the game is JavaScript.
BIN := zendrift

.PHONY: build run test test-engine fmt vet docker clean

build: ## compile the single binary
	go build -trimpath -ldflags="-s -w" -o $(BIN) .

run: build ## run it on :3000
	PORT=3000 ./$(BIN)

test: ## Go handler tests + JavaScript engine tests
	go test ./...
	node --test test/

test-engine: ## only the JavaScript engine tests
	node --test test/

fmt:
	gofmt -l -w .

vet:
	go vet ./...

docker: ## container image, ~15 MB
	docker build -t zen-drift .

clean:
	rm -f $(BIN)

# vCards Go — development commands (the artisan of this project)
BINARY  := vcards-server
GO      := go

.PHONY: help run build test vet fmt tidy clean docker

help: ## show this help
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-10s\033[0m %s\n", $$1, $$2}'

run: ## run the server (auto-migrates + seeds on first boot)
	$(GO) run ./cmd/server

build: ## compile the release binary
	$(GO) build -o $(BINARY) ./cmd/server

test: ## run the unit tests
	$(GO) test ./...

vet: ## run go vet
	$(GO) vet ./...

fmt: ## format all sources
	$(GO) fmt ./...

tidy: ## tidy modules
	$(GO) mod tidy

clean: ## remove build artifacts
	rm -f $(BINARY)
	rm -rf storage/*.sqlite*

docker: ## build the docker image
	docker build -t vcards-go .

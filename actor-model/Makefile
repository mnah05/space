BINARY := actor-model
PKG    := .

.PHONY: all build run fmt fmt-check vet test check clean help

all: check build

build: ## Build the binary
	go build -o $(BINARY) $(PKG)

run: ## Run the program
	go run $(PKG)

fmt: ## Format source files
	gofmt -w .

fmt-check: ## Fail if files are not formatted
	@out="$$(gofmt -l .)"; \
	if [ -n "$$out" ]; then echo "Unformatted files:"; echo "$$out"; exit 1; fi

vet: ## Run go vet
	go vet ./...

test: ## Run tests
	go test ./...

check: fmt-check vet test ## Format check, vet, and test

clean: ## Remove the built binary
	rm -f $(BINARY)

help: ## Show this help
	@grep -E '^[a-zA-Z_-]+:.*?## ' $(MAKEFILE_LIST) | \
		awk 'BEGIN {FS = ":.*?## "}; {printf "  %-10s %s\n", $$1, $$2}'

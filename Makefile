# Makefile for the Ent feature-flags project.
#
#   make generate   # run ent codegen (see ent/generate.go)
#   make build      # build the main binary
#   make run        # run the privacy demo
#   make test       # run all tests
#   make tidy       # go mod tidy
#   make fmt        # gofmt all packages
#   make vet        # go vet all packages
#   make clean      # remove built binary

.PHONY: all build run generate test tidy fmt vet clean help

BINARY := feature-flags
ENT_GEN_DIR := ent

all: build

build: ## Build the main binary
	go build -o $(BINARY) .

run: build ## Build and run the privacy demo
	./$(BINARY)

generate: ## Run Ent code generation via go generate
	go generate ./$(ENT_GEN_DIR)/...

test: ## Run all tests
	go test ./...

tidy: ## Run go mod tidy
	go mod tidy

fmt: ## Format all Go source files
	gofmt -w .

vet: ## Vet all Go packages
	go vet ./...

clean: ## Remove the built binary
	rm -f $(BINARY)

help: ## Show this help message
	@grep -E '^[a-zA-Z_-]+:.*?## ' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-20s\033[0m %s\n", $$1, $$2}'

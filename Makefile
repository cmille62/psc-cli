
cnf ?= .env.example
include $(cnf)
export $(shell sed 's/=.*//' $(cnf))

.DEFAULT_GOAL := help

GO_VERSION_REQUIRED := $(shell awk '/^go / {print $$2}' go.mod)

.PHONY: help
help:
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "\033[36m%-30s\033[0m %s\n", $$1, $$2}' $(MAKEFILE_LIST)

.PHONY: clean
clean:
	@echo "Cleaning the project..."
	rm -f psccli

check-go-version: ## Validate minimum Go version required
    @echo "Required Go version: $(GO_VERSION_REQUIRED)"
    @go_version=$$(go version | awk '{print $$3}' | sed 's/go//'); \
    printf '%s\n%s\n' "$(GO_VERSION_REQUIRED)" "$$go_version" | sort -V -C || { \
        echo "Error: Go version >= $(GO_VERSION_REQUIRED) is required, but found $$go_version"; exit 1; }

build: check-go-version clean ## Handles building the cli tool
	@echo "Building the project..."
	go build -o psccli 

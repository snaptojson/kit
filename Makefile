SHELL := /usr/bin/env bash

# Tools come from PATH first, then from the directory `go install` writes to.
GOLANGCI_LINT ?= $(shell command -v golangci-lint 2>/dev/null || echo "$$(go env GOPATH)/bin/golangci-lint")

.PHONY: help hooks fmt lint test

hooks: ## install the git hooks from lefthook.yml
	lefthook install

help: ## list targets
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  %-8s %s\n", $$1, $$2}'

fmt: ## format the tree with the linter's formatters
	$(GOLANGCI_LINT) fmt

lint: ## golangci-lint with the hardened set in .golangci.yml
	$(GOLANGCI_LINT) run ./...

test: ## the package tests
	go test -count=1 ./...

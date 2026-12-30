# `make` on its own lists the commands.

GOLANGCI_LINT_VERSION := v2.16.0
GOLANGCI_LINT := bin/golangci-lint-$(GOLANGCI_LINT_VERSION)

.DEFAULT_GOAL := help
.PHONY: help run check format-check lint test format

help: ## List the commands
	@grep -E '^[a-z-]+:.*## ' $(MAKEFILE_LIST) | awk -F ':.*## ' '{ printf "make %-14s %s\n", $$1, $$2 }'

run: ## Start the public API on http://localhost:8080
	HOST=localhost go run ./cmd/api

check: format-check lint test ## Run everything a pull request must pass

format-check: ## Check the formatting
	@files="$$(gofmt -l cmd internal)"; \
	if [ -n "$$files" ]; then echo "Not formatted. Run 'make format':"; echo "$$files"; exit 1; fi

lint: $(GOLANGCI_LINT) ## Look for common mistakes
	$(GOLANGCI_LINT) run

test: ## Run the tests, and the checks of this repo's own rules
	go test -race ./...

format: ## Fix the formatting
	gofmt -w cmd internal

# Downloads the linter the first time, and again when its version changes.
$(GOLANGCI_LINT):
	GOBIN="$(CURDIR)/bin" go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@$(GOLANGCI_LINT_VERSION)
	mv bin/golangci-lint $@

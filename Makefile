# `make` on its own lists the commands.

# Each tool's version is fixed in its own go.mod, in tools/. Go downloads and builds a tool the first
# time it is used.
GOLANGCI_LINT := go tool -modfile=tools/golangci-lint/go.mod golangci-lint
GITLEAKS := go tool -modfile=tools/gitleaks/go.mod gitleaks
GOVULNCHECK := go tool -modfile=tools/govulncheck/go.mod govulncheck

.DEFAULT_GOAL := help
.PHONY: help run check format-check lint test secrets vulnerabilities format

help: ## List the commands
	@grep -E '^[a-z-]+:.*## ' $(MAKEFILE_LIST) | awk -F ':.*## ' '{ printf "make %-16s %s\n", $$1, $$2 }'

run: ## Start the public API on http://localhost:8080
	HOST=localhost go run ./cmd/api

check: format-check lint test ## Check the formatting, look for mistakes and run the tests

format-check: ## Check the formatting
	@files="$$(gofmt -l cmd internal)"; \
	if [ -n "$$files" ]; then echo "Not formatted. Run 'make format':"; echo "$$files"; exit 1; fi

lint: ## Look for common mistakes
	$(GOLANGCI_LINT) run

test: ## Run the tests, and the checks of this repo's own rules
	go test -race ./...

# -m includes merge commits, which gitleaks leaves out by default.
secrets: ## Look for passwords and keys in every commit
	$(GITLEAKS) git --no-banner --redact --log-opts="--all --full-history -m" .

vulnerabilities: ## Look for known security problems in Go and in the libraries we use
	$(GOVULNCHECK) ./...

format: ## Fix the formatting
	gofmt -w cmd internal

# `make` on its own lists the commands.

# Each tool's version is fixed in its own go.mod, in tools/. Go downloads and builds a tool the first
# time it is used.
GOLANGCI_LINT := go tool -modfile=tools/golangci-lint/go.mod golangci-lint
GITLEAKS := go tool -modfile=tools/gitleaks/go.mod gitleaks
GOVULNCHECK := go tool -modfile=tools/govulncheck/go.mod govulncheck
OASDIFF := go tool -modfile=tools/oasdiff/go.mod oasdiff

# The API contract, and the branch whose version of it a change is compared with.
CONTRACT := api/openapi.yaml
CONTRACT_BASE := origin/main

.DEFAULT_GOAL := help
.PHONY: help run key check format-check lint test contract secrets vulnerabilities format

help: ## List the commands
	@grep -E '^[a-z-]+:.*## ' $(MAKEFILE_LIST) | awk -F ':.*## ' '{ printf "make %-16s %s\n", $$1, $$2 }'

run: ## Start the public API on http://localhost:8080
	@if [ -f .env ]; then set -a; . ./.env; set +a; fi; HOST=localhost go run ./cmd/api

key: ## Create an API key, and show the setting that it needs
	@go run ./cmd/newkey

check: format-check lint test ## Check the formatting, look for mistakes and run the tests

format-check: ## Check the formatting
	@files="$$(gofmt -l cmd internal)"; \
	if [ -n "$$files" ]; then echo "Not formatted. Run 'make format':"; echo "$$files"; exit 1; fi

lint: ## Look for common mistakes
	$(GOLANGCI_LINT) run

test: ## Run the tests, and the checks of this repo's own rules
	go test -race ./...

# The comparison starts where this branch left main, so that what main gained since isn't reported as
# removed. The tool accepts some changes that we don't, such as removing a field that isn't always sent.
# api/severity.txt has those, one for each line.
contract: ## Check the API contract, and that a change to it can't break a released app
	$(OASDIFF) validate --fail-on INFO $(CONTRACT)
	@base="$$(git merge-base $(CONTRACT_BASE) HEAD)" || exit 1; \
	if git cat-file -e "$$base:$(CONTRACT)" 2>/dev/null; then \
		$(OASDIFF) breaking --fail-on WARN --severity-levels api/severity.txt "$$base:$(CONTRACT)" $(CONTRACT); \
	else \
		echo "$(CONTRACT_BASE) has no contract yet, so there is nothing to compare with"; \
	fi

# -m includes merge commits, which gitleaks leaves out by default.
secrets: ## Look for passwords and keys in every commit
	$(GITLEAKS) git --no-banner --redact --log-opts="--all --full-history -m" .

vulnerabilities: ## Look for known security problems in Go and in the libraries we use
	$(GOVULNCHECK) ./...

format: ## Fix the formatting
	gofmt -w cmd internal

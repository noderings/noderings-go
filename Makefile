# golangci-lint version; CI pins the same one in .github/workflows/ci.yml.
GOLANGCI_LINT_VERSION ?= 2.16.0

.PHONY: check lint fmt test tidy-check generate-check hooks golangci-version

# Full local gate, the same commands CI runs.
check: lint tidy-check generate-check test

# Lint and format check. The second run covers the files behind the "live" build tag.
lint: golangci-version
	golangci-lint run
	golangci-lint run --build-tags live

# Rewrites files with gofumpt and goimports.
fmt: golangci-version
	golangci-lint fmt

test:
	go vet ./...
	go test -race ./...

tidy-check:
	go mod tidy -diff

# Fails when zz_generated_*.go do not match api/openapi.json and internal/gen.
generate-check:
	@before=$$(cat zz_generated_*.go | sha256sum); \
	go generate ./...; \
	after=$$(cat zz_generated_*.go | sha256sum); \
	[ "$$before" = "$$after" ] || { echo "Generated code was stale; go generate ./... has rewritten it. Review and commit the result."; exit 1; }

# Run once per clone: lint before every push.
hooks:
	git config core.hooksPath .githooks

golangci-version:
	@v=$$(golangci-lint version --short 2>/dev/null) || { echo "golangci-lint is not installed; install v$(GOLANGCI_LINT_VERSION): https://golangci-lint.run/docs/welcome/install/"; exit 1; }; \
	[ "$$v" = "$(GOLANGCI_LINT_VERSION)" ] || { echo "golangci-lint v$(GOLANGCI_LINT_VERSION) is required (the version CI runs), found v$$v"; exit 1; }

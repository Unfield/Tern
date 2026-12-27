.DEFAULT_GOAL := help

VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
LDFLAGS := -s -w -X github.com/Unfield/Tern/internal/version.Version=$(VERSION)

.PHONY: help
help: ## Show this help
	@awk 'BEGIN {FS = ":.*## "} /^[a-zA-Z_-]+:.*## / {printf "  \033[36m%-10s\033[0m %s\n", $$1, $$2}' $(MAKEFILE_LIST)

.PHONY: build
build: ## Build the tern CLI into ./bin
	go build -trimpath -ldflags "$(LDFLAGS)" -o bin/tern ./cmd/tern

.PHONY: test
test: ## Run Go tests with the race detector
	go test -race -count=1 ./...
	# Tern Native: the compiled bundle and QuickJS make the same views.
	cd examples/native-todo && go test -count=1 ./core/
	# The client package's unit tests (vitest), as CI runs them.
	cd packages/tern && pnpm test
	# tern.land's docs: every page renders, links between pages resolve.
	cd website && go test -count=1 ./internal/docs/

.PHONY: vet
vet: ## Run go vet
	go vet ./...
	# Binaries tern build makes without the JavaScript engine.
	go vet -tags tern_nojs ./internal/ssr/ ./kit/

.PHONY: lint
lint: ## Run golangci-lint and the TypeScript typecheck
	golangci-lint run
	pnpm -r typecheck

.PHONY: fmt
fmt: ## Format Go code
	golangci-lint fmt

.PHONY: tidy
tidy: ## Tidy go.mod and the examples' go.mod files
	go mod tidy
	for d in examples/*/ benchmarks/vs-sveltekit/tern/ website/; do (cd $$d && go mod tidy); done

.PHONY: check
check: vet lint test ## Run what CI runs, except the examples' tests (check-examples)
	go mod tidy -diff
	for d in examples/*/ benchmarks/vs-sveltekit/tern/ website/; do (cd $$d && go mod tidy -diff) || exit 1; done

.PHONY: check-examples
check-examples: ## Run the examples' Go tests that CI runs (Tern Native's headless runs; ~3 min)
	# The examples build with packages/tern's dist: build it from the sources.
	cd packages/tern && pnpm build >/dev/null
	# Shelf and the UI gallery: the web app's tests and TestNative, which
	# runs the app's pages in the native router headless (and, for the
	# gallery, in both engines). Their tests need the built app; the tag
	# has them render with its compiled renderer.
	cd examples/shelf && go tool tern build && go test -count=1 -tags tern_native ./...
	cd examples/ui && go tool tern build && go test -count=1 -tags tern_native ./...
	# native-offline: an app with pages and no server, in the native router.
	cd examples/native-offline && go tool tern gen >/dev/null && go test -count=1 ./...
	# native-todo: its module and the compiled bundle against QuickJS. The
	# bundle is committed (CI tests it without Node.js): made anew here, so
	# that it doesn't fall behind. Commit it when it changed.
	cd examples/native-todo && go tool tern native bundle -o core/bundle && go test -count=1 ./...

.PHONY: ui-snapshots
ui-snapshots: ## Retake examples/ui's screenshot baselines (Linux only)
	@if [ "$$(uname -s)" != Linux ]; then echo "The baselines are Linux screenshots: run the UI snapshots workflow (see CONTRIBUTING.md)."; exit 1; fi
	rm -rf examples/ui/tests/__screenshots__
	cd examples/ui && pnpm exec playwright test tests/visual.spec.ts --update-snapshots=all

.PHONY: clean
clean: ## Remove build output
	rm -rf bin dist

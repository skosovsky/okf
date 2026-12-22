export PATH := $(CURDIR)/.tools/go/bin:$(PATH)
export GOWORK := off
export GOTOOLCHAIN := local
.PHONY: check setup build test lint fmt run integration
check: build lint test
setup:
	bash scripts/setup.sh
build lint test run integration: export GOPROXY := off
build:
	go build ./...
	go build -o bin/ ./cmd/...
test:
	go test -timeout=25m ./...
lint:
	go vet ./...
	@git ls-files -z -co --exclude-standard '*.go' | xargs -0 gofmt -l > .tools/unformatted && { test ! -s .tools/unformatted || { cat .tools/unformatted; exit 1; }; }
	.tools/golangci-lint run ./...
fmt:
	git ls-files -z -co --exclude-standard '*.go' | xargs -0 gofmt -w
run:
	go run ./cmd/okf validate --path knowledge --spec auto --strict --check-links --check-orphans --as-of 2026-09-26 --max-warnings=0 --json
integration:
	go test -race -timeout=25m ./...
	node --test scripts/check-skill-package.test.mjs
	node scripts/check-skill-package.mjs

.PHONY: lint-full
lint-full:
	.tools/golangci-lint run --new-from-rev= ./...

.PHONY: release patch
release:
	@test "$(MAKECMDGOALS)" = "release patch" || { echo 'Usage: make release patch'; exit 2; }
	bash scripts/release-patch.sh
patch: release

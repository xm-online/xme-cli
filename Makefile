BINARY  := xme
PKG     := github.com/xme-digital/xme-cli
VERSION ?= $(shell go run ./tools/version 2>/dev/null || echo 0.0.0-dev)
COMMIT  ?= $(shell git rev-parse --short HEAD 2>/dev/null || echo none)
DATE    ?= $(shell date -u +%Y-%m-%dT%H:%M:%SZ)
LDFLAGS := -s -w -X main.version=$(VERSION) -X main.commit=$(COMMIT) -X main.date=$(DATE)

.PHONY: all build install test test-integration lint vet generate generate-check snapshot install-smoke clean

all: generate lint test build

build:
	go build ./...
	go build -ldflags "$(LDFLAGS)" -o bin/$(BINARY) ./cmd/xme

install:
	go install -ldflags "$(LDFLAGS)" ./cmd/xme

test:
	go test ./...

test-integration:
	go test -tags integration ./test/integration/...

vet:
	go vet ./...

lint: vet
	golangci-lint run

generate:
	go generate ./...

# Fails if generated code is stale (used by CI).
generate-check: generate
	git diff --exit-code -- api internal/api/gen
	@test -z "$$(git status --porcelain -- api internal/api/gen)" || { git status --porcelain -- api internal/api/gen; exit 1; }

snapshot:
	goreleaser build --snapshot --clean

# Installs a real snapshot release with install.sh (needs goreleaser, jq, curl).
install-smoke:
	./scripts/install-smoke.sh

clean:
	rm -rf bin dist

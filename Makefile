BINARY := devorchestrator
PKG := ./cmd/devorchestrator
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo "1.0.0-dev")
COMMIT ?= $(shell git rev-parse --short HEAD 2>/dev/null || echo "none")
DATE ?= $(shell date -u +"%Y-%m-%dT%H:%M:%SZ")
LDFLAGS := -s -w \
	-X github.com/theDeemoonn/DevOrchestrator/internal/version.Version=$(VERSION) \
	-X github.com/theDeemoonn/DevOrchestrator/internal/version.Commit=$(COMMIT) \
	-X github.com/theDeemoonn/DevOrchestrator/internal/version.Date=$(DATE)

.PHONY: build test test-race vet fmt-check coverage cross-build install clean release-snapshot

build:
	CGO_ENABLED=0 go build -ldflags "$(LDFLAGS)" -o bin/$(BINARY) $(PKG)

test:
	go test -v ./...

test-race:
	go test -race -v -cover ./...

vet:
	go vet ./...

fmt-check:
	@test -z "$$(gofmt -l .)" || (echo "Unformatted files:"; gofmt -l .; exit 1)

coverage:
	go test -coverprofile=coverage.out ./...
	go tool cover -func=coverage.out

cross-build:
	@mkdir -p dist
	GOOS=linux   GOARCH=amd64 CGO_ENABLED=0 go build -ldflags "$(LDFLAGS)" -o dist/$(BINARY)-linux-amd64 $(PKG)
	GOOS=linux   GOARCH=arm64 CGO_ENABLED=0 go build -ldflags "$(LDFLAGS)" -o dist/$(BINARY)-linux-arm64 $(PKG)
	GOOS=darwin  GOARCH=amd64 CGO_ENABLED=0 go build -ldflags "$(LDFLAGS)" -o dist/$(BINARY)-darwin-amd64 $(PKG)
	GOOS=darwin  GOARCH=arm64 CGO_ENABLED=0 go build -ldflags "$(LDFLAGS)" -o dist/$(BINARY)-darwin-arm64 $(PKG)
	GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -ldflags "$(LDFLAGS)" -o dist/$(BINARY)-windows-amd64.exe $(PKG)
	GOOS=windows GOARCH=arm64 CGO_ENABLED=0 go build -ldflags "$(LDFLAGS)" -o dist/$(BINARY)-windows-arm64.exe $(PKG)

install: build
	install -d "$(HOME)/.local/bin"
	install -m 0755 bin/$(BINARY) "$(HOME)/.local/bin/$(BINARY)"

clean:
	rm -rf bin dist coverage.out $(BINARY)

release-snapshot:
	goreleaser release --snapshot --clean

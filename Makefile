.PHONY: build test test-cover test-integration lint run clean help

BINARY_NAME := drift-detector
VERSION := 0.1.0
LDFLAGS := -ldflags "-X main.version=$(VERSION)"

build:
	go build $(LDFLAGS) -o bin/$(BINARY_NAME) ./cmd/drift-detector

test:
	go test ./... -count=1

test-cover:
	go test ./... -coverprofile=coverage.out -covermode=atomic
	go tool cover -func=coverage.out

test-integration:
	go test ./test/integration/... -tags=integration -count=1 -v

lint:
	@which golangci-lint > /dev/null 2>&1 || (echo "install golangci-lint: https://golangci-lint.run/welcome/install/" && exit 1)
	golangci-lint run ./...

run: build
	./bin/$(BINARY_NAME) scan --help

clean:
	rm -rf bin/ coverage.out coverage.html

help:
	@echo "Targets: build, test, test-cover, test-integration, lint, run, clean"

BINARY     := gitlab-mcp-server
PKG        := github.com/PARKPARKWOO/gitlab-mcp-server
VERSION    ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
LDFLAGS    := -s -w -X main.version=$(VERSION)

.PHONY: all build run test lint fmt tidy clean docker

all: build

build:
	CGO_ENABLED=0 go build -ldflags "$(LDFLAGS)" -o bin/$(BINARY) ./cmd/server

run:
	go run ./cmd/server

test:
	go test ./...

lint:
	go vet ./...
	@command -v golangci-lint >/dev/null 2>&1 && golangci-lint run || echo "golangci-lint not installed; skipping"

fmt:
	gofmt -w .

tidy:
	go mod tidy

clean:
	rm -rf bin/

docker:
	docker build -t $(BINARY):$(VERSION) -f deploy/docker/Dockerfile .

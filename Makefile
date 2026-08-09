.PHONY: build test install clean

BINARY := taskcli
VERSION ?= 0.1.0
LDFLAGS := -X github.com/timjonez/task-cli/internal/cli.Version=$(VERSION)

build:
	go build -ldflags "$(LDFLAGS)" -o bin/$(BINARY) ./cmd/taskcli

test:
	go test ./...

install:
	go install -ldflags "$(LDFLAGS)" ./cmd/taskcli

clean:
	rm -rf bin

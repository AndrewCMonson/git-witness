.PHONY: build test lint clean install docs docs-serve

VERSION ?= dev
COMMIT  ?= $(shell git rev-parse --short HEAD 2>/dev/null || echo "none")
DATE    ?= $(shell date -u +%Y-%m-%dT%H:%M:%SZ)
LDFLAGS  = -s -w -X main.version=$(VERSION) -X main.commit=$(COMMIT) -X main.date=$(DATE)

build:
	CGO_ENABLED=0 go build -ldflags "$(LDFLAGS)" -o bin/git-witness ./cmd/git-witness

test:
	go test ./... -v -race

lint:
	golangci-lint run ./...

clean:
	rm -rf bin/ dist/

install: build
	cp bin/git-witness $(GOPATH)/bin/git-witness || cp bin/git-witness /usr/local/bin/git-witness

# Quick dev install — builds and puts on PATH so `git witness` works
dev: build
	@echo "Binary at: bin/git-witness"
	@echo "Run: export PATH=\"$(PWD)/bin:\$$PATH\""
	@echo "Then: git witness --help"

# Documentation
docs:
	mkdocs build --strict

docs-serve:
	mkdocs serve

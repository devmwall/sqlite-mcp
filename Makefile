GO ?= go
BINARY := bin/sqlite-mcp

.PHONY: build test vet tidy check install-opencode clean

build:
	$(GO) build -o $(BINARY) ./cmd/sqlite-mcp

test:
	$(GO) test ./...

vet:
	$(GO) vet ./...

tidy:
	$(GO) mod tidy

check: test vet

install-opencode:
	powershell -NoProfile -ExecutionPolicy Bypass -File scripts/install-opencode.ps1

clean:
	rm -rf bin

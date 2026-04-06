.PHONY: build test clean lint run help wasm build-all

BINARY_NAME=porter
BUILD_DIR=bin
GO=go

help:
	@echo "Available targets:"
	@echo "  build      - Build the binary for current platform"
	@echo "  build-all  - Build for linux, darwin, windows"
	@echo "  wasm       - Build WASM module for web integration"
	@echo "  test       - Run all tests"
	@echo "  clean      - Remove build artifacts"
	@echo "  lint       - Run golangci-lint (if installed)"
	@echo "  run        - Run the CLI with default args"

build:
	$(GO) build -o $(BUILD_DIR)/$(BINARY_NAME) ./cmd/porter

build-all:
	GOOS=linux GOARCH=amd64 $(GO) build -o $(BUILD_DIR)/$(BINARY_NAME)-linux-amd64 ./cmd/porter
	GOOS=darwin GOARCH=amd64 $(GO) build -o $(BUILD_DIR)/$(BINARY_NAME)-darwin-amd64 ./cmd/porter
	GOOS=windows GOARCH=amd64 $(GO) build -o $(BUILD_DIR)/$(BINARY_NAME)-windows-amd64.exe ./cmd/porter

wasm:
	GOOS=js GOARCH=wasm $(GO) build -o $(BUILD_DIR)/porter.wasm ./cmd/wasm

test:
	$(GO) test -v ./...

clean:
	rm -rf $(BUILD_DIR)
	$(GO) clean

lint:
	golangci-lint run ./...

run: build
	./$(BUILD_DIR)/$(BINARY_NAME) migrate testdata/sample_dashboard.json

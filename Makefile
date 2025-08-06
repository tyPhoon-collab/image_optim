.PHONY: build clean install test run-example

# Build the binary
build:
	go build -o image_optim

# Clean build artifacts
clean:
	rm -f image_optim
	rm -rf test_data/output/*

# Install dependencies
install:
	go mod tidy
	go mod download

# Run tests (if you add tests later)
test:
	go test ./...

# Run example with test data
run-example: build
	./image_optim -i test_data/input -o test_data/output -s 1200 -q 85

# Build for multiple platforms
build-all:
	GOOS=darwin GOARCH=amd64 go build -o dist/image_optim-darwin-amd64
	GOOS=darwin GOARCH=arm64 go build -o dist/image_optim-darwin-arm64
	GOOS=linux GOARCH=amd64 go build -o dist/image_optim-linux-amd64
	GOOS=windows GOARCH=amd64 go build -o dist/image_optim-windows-amd64.exe

# Create distribution directory
dist-dir:
	mkdir -p dist

# Help
help:
	@echo "Available targets:"
	@echo "  build        - Build the binary"
	@echo "  clean        - Clean build artifacts"
	@echo "  install      - Install dependencies"
	@echo "  test         - Run tests"
	@echo "  run-example  - Run example with test data"
	@echo "  build-all    - Build for multiple platforms"
	@echo "  help         - Show this help message"

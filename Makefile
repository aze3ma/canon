.PHONY: build test clean run install lint fmt vet

# Build the canon binary
build:
	go build -o canon ./cmd/canon

# Run tests
test:
	go test ./...

# Run tests with coverage
test-coverage:
	go test -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html

# Run tests with verbose output
test-verbose:
	go test -v ./...

# Clean build artifacts
clean:
	rm -f canon
	rm -f coverage.out coverage.html

# Install canon to GOPATH/bin
install:
	go install ./cmd/canon

# Run linter (requires golangci-lint)
lint:
	golangci-lint run

# Format code
fmt:
	go fmt ./...

# Run go vet
vet:
	go vet ./...

# Run all checks (fmt, vet, test)
check: fmt vet test

# Build for multiple platforms
build-all:
	GOOS=linux GOARCH=amd64 go build -o canon-linux-amd64 ./cmd/canon
	GOOS=darwin GOARCH=amd64 go build -o canon-darwin-amd64 ./cmd/canon
	GOOS=darwin GOARCH=arm64 go build -o canon-darwin-arm64 ./cmd/canon
	GOOS=windows GOARCH=amd64 go build -o canon-windows-amd64.exe ./cmd/canon

# Quick local test (requires built binary)
test-local: build
	@echo "Testing canon locally..."
	@./canon version
	@mkdir -p /tmp/canon-test-local && cd /tmp/canon-test-local && \
		$(PWD)/canon init && \
		$(PWD)/canon list && \
		$(PWD)/canon check --change "test change" && \
		$(PWD)/canon explain example-decision && \
		$(PWD)/canon export -o test.json && \
		echo "✓ Local tests passed"

# Default target
.DEFAULT_GOAL := build



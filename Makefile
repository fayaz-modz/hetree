BINARY_NAME=hetree
GO_FILES=$(shell find . -name '*.go')

.PHONY: all build install dev clean

all: build

build:
	@echo "Building..."
	go build -o $(BINARY_NAME) ./cmd/hetree

install:
	@echo "Installing..."
	go install ./cmd/hetree

dev:
	@echo "Running in dev mode..."
	go run ./cmd/hetree

clean:
	@echo "Cleaning..."
	go clean
	rm -f $(BINARY_NAME)

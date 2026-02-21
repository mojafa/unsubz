.PHONY: build run test tidy install

BINARY_NAME := unsubz
INSTALL_PATH := $(shell go env GOPATH)/bin/$(BINARY_NAME)

build:
	go build -o $(BINARY_NAME) ./cmd/main.go

install: build
	@mkdir -p $(dir $(INSTALL_PATH))
	cp $(BINARY_NAME) $(INSTALL_PATH)
	@echo "Installed to $(INSTALL_PATH)"
	@echo "Ensure $(shell go env GOPATH)/bin is in your PATH"

run: build
	./$(BINARY_NAME) $(ARGS)

test:
	go test ./...

tidy:
	go mod tidy

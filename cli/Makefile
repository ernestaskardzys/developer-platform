.PHONY: build test lint install clean

BINARY := bin/devctl

build:
	go build -o $(BINARY) ./main.go

install:
	go install ./main.go

test:
	go test ./...

lint:
	golangci-lint run ./...

clean:
	rm -rf bin/

# Download dependencies and tidy go.sum
deps:
	go mod tidy
	go mod download

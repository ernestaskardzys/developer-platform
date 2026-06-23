.PHONY: build run test lint docker-build

APP := go-hello
IMAGE := $(APP):latest
PORT := 8080

build:
	go build -o bin/$(APP) ./main.go

run:
	PORT=$(PORT) go run ./main.go

test:
	go test ./... -v

lint:
	golangci-lint run ./...

docker-build:
	docker build -t $(IMAGE) .

docker-run: docker-build
	docker run -p $(PORT):$(PORT) $(IMAGE)

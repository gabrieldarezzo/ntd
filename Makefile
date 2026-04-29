.PHONY: build test lint run docker-up docker-down

build:
	go build -ldflags="-s -w" -o bin/ntd ./cmd/server

test:
	go test ./... -race -cover

lint:
	golangci-lint run ./...

run:
	go run ./cmd/server

docker-up:
	docker-compose up --build

docker-down:
	docker-compose down

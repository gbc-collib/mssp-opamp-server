.PHONY: build test lint run

build:
	go build -o bin/opamp-server ./cmd/server

test:
	go test ./... -count=1 -race

lint:
	go vet ./...
	staticcheck ./...

run:
	go run ./cmd/server -config config.yaml

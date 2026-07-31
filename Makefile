.PHONY: build run up down test clean

build:
	go build -o bin/osto-cli ./cmd/cli/main.go

run: build
	./bin/osto-cli

up:
	docker compose up --build -d

down:
	docker compose down -v

test:
	go test -v ./...

clean:
	rm -rf bin/

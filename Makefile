.PHONY: up down logs build test mocks

mocks:
	go generate ./...

up:
	docker compose up --build -d

down:
	docker compose down

logs:
	docker compose logs -f

build:
	docker compose build

test:
	go test ./...

.PHONY: up down build seed seed-bulk test test-cover api-test api-dev frontend-install frontend-dev

AIR := $(shell command -v air 2>/dev/null || echo $(shell go env GOPATH)/bin/air)

up:
	docker compose up -d --build

down:
	docker compose down

build:
	docker compose build

seed:
	docker compose run --rm api /app/seed

seed-bulk:
	docker compose run --rm api /app/seed-bulk

test: api-test

api-test:
	cd api && go test ./... -coverprofile=coverage.out
	cd api && go tool cover -func=coverage.out

test-cover: api-test

api-dev:
	cd api && $(AIR)

frontend-install:
	cd frontend && npm install

frontend-dev:
	cd frontend && npm run dev

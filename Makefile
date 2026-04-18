.PHONY: help dev dev-api dev-web test api-test web-build build docker-up docker-down

help:
	@echo "Lab-X common commands"
	@echo ""
	@echo "  make dev         # start the full stack with Docker Compose"
	@echo "  make dev-api     # run the Go API locally"
	@echo "  make dev-web     # run the web app locally"
	@echo "  make test        # run backend tests"
	@echo "  make api-test    # run backend tests"
	@echo "  make web-build   # build the frontend"
	@echo "  make build       # build frontend then backend binary"
	@echo "  make docker-up   # docker compose up --build -d"
	@echo "  make docker-down # docker compose down"

dev:
	docker compose up --build

dev-api:
	go run ./cmd/server

dev-web:
	cd web && npm run dev

test: api-test

api-test:
	go test ./...

web-build:
	cd web && npm run build

build: web-build
	go build -o bin/labx-server ./cmd/server

docker-up:
	docker compose up --build -d

docker-down:
	docker compose down

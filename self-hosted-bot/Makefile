.PHONY: help build run docker-build docker-up docker-down docker-logs clean

help:
	@echo "Available commands:"
	@echo "  make build       - Build the bot binary"
	@echo "  make run         - Run the bot directly"
	@echo "  make docker-build - Build Docker image"
	@echo "  make docker-up   - Start bot with Docker Compose"
	@echo "  make docker-down - Stop bot"
	@echo "  make docker-logs - View bot logs"
	@echo "  make clean       - Clean build artifacts"

build:
	go build -o brother-johnson .

run:
	go run main.go

docker-build:
	docker-compose build

docker-up:
	docker-compose up -d

docker-down:
	docker-compose down

docker-logs:
	docker-compose logs -f

clean:
	rm -f brother-johnson
	docker-compose down --rmi local
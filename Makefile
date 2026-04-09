.PHONY: build run test test-integration lint migrate-up migrate-down sqlc swagger docker-up docker-down

APP_NAME=pismo-api
BUILD_DIR=bin

build:
	go build -o $(BUILD_DIR)/$(APP_NAME) ./cmd/api

run:
	go run ./cmd/api

test:
	go test -v -race -count=1 -coverprofile=coverage.out ./...

test-unit:
	go test -v -race -count=1 -short ./...

test-integration:
	go test -v -race -count=1 -run Integration ./...

coverage: test
	go tool cover -html=coverage.out -o coverage.html

lint:
	golangci-lint run ./...

sqlc:
	sqlc generate

swagger:
	swag init -g cmd/api/main.go -o docs --parseDependency --parseInternal

migrate-up:
	migrate -path db/migrations -database "$(DATABASE_URL)" up

migrate-down:
	migrate -path db/migrations -database "$(DATABASE_URL)" down 1

docker-up:
	docker compose up --build -d

docker-down:
	docker compose down -v

clean:
	rm -rf $(BUILD_DIR) coverage.out coverage.html

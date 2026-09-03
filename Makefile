run:
	go run ./cmd/main.go

docker-up:
	docker-compose up -d --build

docker-down:
	docker-compose down

swagger:
	swag init -g ./internal/app/app.go -o ./docs

docker-build:
	docker build -t noanme/post-app:latest .

docker-push:
	docker push noanme/post-app:latest

DB_URL="postgres://postgres:Noname0212@localhost:5432/article?sslmode=disable"
MIGRATIONS_PATH=./migrations

.PHONY: migrate-up migrate-down migrate-force

migrate-up:
	migrate -path $(MIGRATIONS_PATH) -database $(DB_URL) up

migrate-down:
	migrate -path $(MIGRATIONS_PATH) -database $(DB_URL) down 1


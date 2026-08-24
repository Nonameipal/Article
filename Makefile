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
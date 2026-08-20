run:
	go run ./cmd/main.go

docker-up:
	docker-compose up -d --build

docker-down:
	docker-compose down
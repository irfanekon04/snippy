.PHONY: build run test docker-up docker-down docker-logs fmt vet tidy

build:
	go build -o bin/snippy ./cmd/snippy

run: build
	./bin/snippy

test:
	go test -v ./...

fmt:
	go fmt ./...

vet:
	go vet ./...

tidy:
	go mod tidy

docker-up:
	docker compose up -d

docker-down:
	docker compose down

docker-logs:
	docker compose logs -f

dev: docker-up
	@sleep 3
	go run ./cmd/snippy

install-tools:
	go install github.com/a-h/templ/cmd/templ@latest
	go install github.com/sqlc-dev/sqlc/cmd/sqlc@latest
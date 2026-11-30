.PHONY: run build test vet fmt swagger docker-build docker-dev lint hooks

-include .env

run:
	go run ./cmd/api

build:
	go build -o bin/ ./cmd/...

test:
	go test ./...

vet:
	go vet ./...

fmt:
	gofmt -w cmd config db internal migrate

docker-build:
	docker build -t auth-api .

docker-dev:
	docker run --rm -it \
		-p $(PORT):8080 \
		--env-file .env \
		-e HTTP_ADDR=0.0.0.0:8080 \
		-v "$(CURDIR)":/app \
		-v /app/tmp \
		auth-api

swagger:
	swag init -g cmd/api/main.go -o docs --parseInternal

# Lint (golangci-lint v2, config dans .golangci.yml). Voir docs/PIPELINE.md.
lint:
	golangci-lint run ./...

# Active les hooks git du repo (lint + tests avant chaque push).
hooks:
	git config core.hooksPath .githooks

.PHONY: run build check test test-integration cover mocks swag

run:
	set -a && . ./.env && set +a && go run ./cmd/api

build:
	go build ./...

# Проверка перед коммитом. Каждая команда обязана вернуть 0.
check: swag
	go build ./...
	go vet ./...
	go test ./...
	git diff --exit-code -- docs

test:
	go test ./...

# Интеграционные и API-тесты поднимают Postgres в Docker через testcontainers.
test-integration:
	go test -tags integration -count=1 ./tests/...

cover:
	go test -coverprofile=coverage.out ./internal/service/... ./internal/textutil/... ./internal/auth/...
	go tool cover -func=coverage.out | tail -1

mocks:
	go tool mockery

swag:
	go tool swag init -g cmd/api/main.go -o docs --parseInternal --outputTypes go,json,yaml

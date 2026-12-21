# backend/Makefile
.PHONY: help run build test test-unit test-integration lint swag tidy clean

# Показать доступные команды
help:
	@echo "Доступные команды:"
	@echo "  make run               — запустить сервер локально"
	@echo "  make build             — собрать бинарь в bin/server"
	@echo "  make test              — unit-тесты"
	@echo "  make swag              — сгенерировать swagger docs"
	@echo "  make tidy              — go mod tidy"
	@echo "  make clean             — удалить bin/, uploads/, logs/, coverage.out"

# Запуск локально (из backend/)
run:
	go run ./cmd/main.go

# Сборка
build:
	CGO_ENABLED=0 go build -ldflags="-s -w" -o bin/server ./cmd/main.go

# Unit-тесты
test:
	go test ./... -race -coverprofile=coverage.out

# Swagger
swag:
	swag init -g cmd/main.go -o docs -d ./internal --parseDependency --parseInternal

# Зависимости
tidy:
	go mod tidy

# Очистка
clean:
	rm -rf bin/ uploads/ logs/ coverage.out
.PHONY: help build run test clean docker-build docker-up docker-down docker-logs swag deps

help: ## Показать помощь
	@echo "Доступные команды:"
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-20s\033[0m %s\n", $$1, $$2}'

deps: ## Установить зависимости
	@echo "Установка зависимостей..."
	go mod download
	go mod tidy

swag: ## Сгенерировать Swagger документацию
	@echo "Генерация Swagger документации..."
	swag init -g cmd/api/main.go -o docs

build: swag ## Собрать приложение локально
	@echo "Сборка приложения..."
	go build -o bin/api cmd/api/main.go

run: ## Запустить приложение локально
	@echo "Запуск приложения..."
	go run cmd/api/main.go

test: ## Запустить тесты
	@echo "Запуск тестов..."
	go test -v -cover ./...

clean: ## Очистить сгенерированные файлы
	@echo "Очистка..."
	rm -rf bin/
	rm -rf docs/

docker-build: ## Собрать Docker образ
	@echo "Сборка Docker образа..."
	docker build -f docker/Dockerfile -t subscription-service:latest .

docker-up: ## Запустить все сервисы через Docker Compose
	@echo "Запуск Docker Compose..."
	docker compose -f docker/docker-compose.yml up -d --build

docker-down: ## Остановить все сервисы Docker Compose
	@echo "Остановка Docker Compose..."
	docker compose -f docker/docker-compose.yml down

docker-restart: ## Перезапустить все сервисы
	@echo "Перезапуск Docker Compose..."
	docker compose -f docker/docker-compose.yml restart

docker-logs: ## Показать логи Docker Compose
	docker compose -f docker/docker-compose.yml logs -f

docker-logs-app: ## Показать логи только приложения
	docker compose -f docker/docker-compose.yml logs -f app

docker-ps: ## Показать статус контейнеров
	docker compose -f docker/docker-compose.yml ps

docker-clean: docker-down ## Полная очистка (контейнеры, volumes, образы)
	@echo "Полная очистка Docker..."
	docker compose -f docker/docker-compose.yml down -v --rmi local
	docker system prune -f

fmt: ## Форматировать код
	@echo "Форматирование кода..."
	go fmt ./...

lint: ## Запустить линтер
	@echo "Запуск линтера..."
	golangci-lint run || echo "Установите golangci-lint для проверки кода"
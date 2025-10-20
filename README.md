cat > README.md << 'EOF'
# Subscription Service

REST API сервис для управления подписками пользователей с интеграцией Kafka и PostgreSQL.

## Технологии

- **Go 1.25.0** - язык программирования
- **PostgreSQL 16** - база данных
- **Apache Kafka** - очередь сообщений
- **Docker & Docker Compose** - контейнеризация
- **Swagger** - документация API

## Архитектура
```
┌─────────────┐      ┌──────────────┐      ┌─────────────┐
│   Kafka     │─────▶│     App      │─────▶│ PostgreSQL  │
│  (Events)   │      │  (Go Service)│      │   (Store)   │
└─────────────┘      └──────────────┘      └─────────────┘
                            │
                            ▼
                     ┌─────────────┐
                     │   Cache     │
                     │  (Memory)   │
                     └─────────────┘
```

## Быстрый старт

### Предварительные требования

- Docker 20.10+
- Docker Compose 2.0+
- Make (опционально)

### Запуск приложения
```bash
# 1. Клонировать репозиторий
git clone <repository-url>
cd subscription-service

# 2. Запустить все сервисы
make docker-up

# Или без Make:
docker compose -f docker/docker-compose.yml up -d --build
```

### Проверка статуса
```bash
# Проверить статус контейнеров
make docker-ps

# Посмотреть логи
make docker-logs

# Логи только приложения
make docker-logs-app
```

### Доступ к сервисам

- **API**: http://localhost:8080/api/v1
- **Swagger UI**: http://localhost:8080/swagger/index.html
- **Health Check**: http://localhost:8080/api/v1/health
- **PostgreSQL**: localhost:5432
- **Kafka**: localhost:9093

## API Endpoints

### Subscriptions

- `POST /api/v1/subscriptions` - Создать подписку
- `GET /api/v1/subscriptions/{id}` - Получить подписку
- `PUT /api/v1/subscriptions/{id}` - Обновить подписку
- `DELETE /api/v1/subscriptions/{id}` - Удалить подписку
- `GET /api/v1/subscriptions` - Список подписок
- `GET /api/v1/subscriptions/cost` - Вычислить стоимость

### Monitoring

- `GET /api/v1/health` - Health check
- `GET /api/v1/cache/stats` - Статистика кеша

## Примеры использования

См. раздел "Примеры использования" ниже.

## Остановка сервисов
```bash
# Остановить все контейнеры
make docker-down

# Полная очистка (включая volumes и образы)
make docker-clean
```

## Разработка
```bash
# Установить зависимости
make deps

# Сгенерировать Swagger документацию
make swag

# Форматировать код
make fmt

# Запустить тесты
make test
```

## Переменные окружения

См. файл `.env.example` для списка всех доступных переменных.

## Лицензия
MIT
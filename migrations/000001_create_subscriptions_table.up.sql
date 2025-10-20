-- Создание расширения для поддержки UUID
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- Создание таблицы подписок
CREATE TABLE IF NOT EXISTS subscriptions (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    service_name VARCHAR(255) NOT NULL,
    price INTEGER NOT NULL CHECK (price >= 0),
    user_id UUID NOT NULL,
    start_date VARCHAR(7) NOT NULL CHECK (start_date ~ '^\d{2}-\d{4}$'),
    end_date VARCHAR(7) CHECK (end_date IS NULL OR end_date ~ '^\d{2}-\d{4}$'),
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);

-- Создание индексов для оптимизации запросов
CREATE INDEX idx_subscriptions_user_id ON subscriptions(user_id);
CREATE INDEX idx_subscriptions_service_name ON subscriptions(service_name);
CREATE INDEX idx_subscriptions_start_date ON subscriptions(start_date);
CREATE INDEX idx_subscriptions_end_date ON subscriptions(end_date);
CREATE INDEX idx_subscriptions_created_at ON subscriptions(created_at DESC);

-- Композитный индекс для фильтрации по пользователю и сервису
CREATE INDEX idx_subscriptions_user_service ON subscriptions(user_id, service_name);

-- Комментарии к таблице и колонкам
COMMENT ON TABLE subscriptions IS 'Таблица хранения информации о подписках пользователей';
COMMENT ON COLUMN subscriptions.id IS 'Уникальный идентификатор подписки';
COMMENT ON COLUMN subscriptions.service_name IS 'Название сервиса предоставляющего подписку';
COMMENT ON COLUMN subscriptions.price IS 'Стоимость месячной подписки в рублях';
COMMENT ON COLUMN subscriptions.user_id IS 'Идентификатор пользователя';
COMMENT ON COLUMN subscriptions.start_date IS 'Дата начала подписки в формате MM-YYYY';
COMMENT ON COLUMN subscriptions.end_date IS 'Дата окончания подписки в формате MM-YYYY (может быть NULL)';
COMMENT ON COLUMN subscriptions.created_at IS 'Время создания записи';
COMMENT ON COLUMN subscriptions.updated_at IS 'Время последнего обновления записи';
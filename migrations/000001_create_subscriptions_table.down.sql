-- Удаление индексов
DROP INDEX IF EXISTS idx_subscriptions_user_service;
DROP INDEX IF EXISTS idx_subscriptions_created_at;
DROP INDEX IF EXISTS idx_subscriptions_end_date;
DROP INDEX IF EXISTS idx_subscriptions_start_date;
DROP INDEX IF EXISTS idx_subscriptions_service_name;
DROP INDEX IF EXISTS idx_subscriptions_user_id;

-- Удаление таблицы
DROP TABLE IF EXISTS subscriptions;

-- Удаление расширения (опционально, если оно не используется другими таблицами)
-- DROP EXTENSION IF EXISTS "uuid-ossp";
package database

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/112Alex/subscription-service/internal/config"
	_ "github.com/lib/pq" // Импортируем драйвер PostgreSQL
	"github.com/sirupsen/logrus"
)

// PostgresDB представляет подключение к PostgreSQL
type PostgresDB struct {
	DB *sql.DB
}

// NewPostgresDB создает новое подключение к PostgreSQL
// Принимает конфигурацию БД и возвращает экземпляр PostgresDB или ошибку
func NewPostgresDB(cfg config.DatabaseConfig) (*PostgresDB, error) {
	logrus.Info("Подключение к PostgreSQL...")

	// Открываем соединение с БД
	db, err := sql.Open("postgres", cfg.GetDSN())
	if err != nil {
		return nil, fmt.Errorf("ошибка открытия соединения с БД: %w", err)
	}

	// Настройка connection pool для оптимальной производительности
	db.SetMaxOpenConns(cfg.MaxOpenConns)       // Максимальное количество открытых соединений
	db.SetMaxIdleConns(cfg.MaxIdleConns)       // Максимальное количество idle соединений
	db.SetConnMaxLifetime(cfg.ConnMaxLifetime) // Максимальное время жизни соединения

	logrus.WithFields(logrus.Fields{
		"max_open_conns":    cfg.MaxOpenConns,
		"max_idle_conns":    cfg.MaxIdleConns,
		"conn_max_lifetime": cfg.ConnMaxLifetime,
	}).Debug("Настройки connection pool установлены")

	// Проверяем соединение с БД
	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("ошибка проверки соединения с БД: %w", err)
	}

	logrus.Info("Успешное подключение к PostgreSQL")

	return &PostgresDB{DB: db}, nil
}

// Close закрывает соединение с БД
// Возвращает ошибку если не удалось корректно закрыть соединение
func (p *PostgresDB) Close() error {
	logrus.Info("Закрытие соединения с PostgreSQL...")
	if err := p.DB.Close(); err != nil {
		return fmt.Errorf("ошибка закрытия соединения с БД: %w", err)
	}
	logrus.Info("Соединение с PostgreSQL закрыто")
	return nil
}

// HealthCheck проверяет работоспособность подключения к БД
// Возвращает ошибку если БД недоступна
func (p *PostgresDB) HealthCheck() error {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	if err := p.DB.PingContext(ctx); err != nil {
		return fmt.Errorf("БД недоступна: %w", err)
	}

	return nil
}

// GetStats возвращает статистику connection pool
func (p *PostgresDB) GetStats() sql.DBStats {
	return p.DB.Stats()
}

// LogStats логирует статистику connection pool
func (p *PostgresDB) LogStats() {
	stats := p.GetStats()
	logrus.WithFields(logrus.Fields{
		"open_connections":    stats.OpenConnections,
		"in_use":              stats.InUse,
		"idle":                stats.Idle,
		"wait_count":          stats.WaitCount,
		"wait_duration":       stats.WaitDuration,
		"max_idle_closed":     stats.MaxIdleClosed,
		"max_lifetime_closed": stats.MaxLifetimeClosed,
	}).Debug("Статистика connection pool PostgreSQL")
}

package main

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/112Alex/subscription-service/internal/cache"
	"github.com/112Alex/subscription-service/internal/config"
	"github.com/112Alex/subscription-service/internal/database"
	httpHandler "github.com/112Alex/subscription-service/internal/handler/http"
	"github.com/112Alex/subscription-service/internal/kafka"
	"github.com/112Alex/subscription-service/internal/repository/postgres"
	"github.com/112Alex/subscription-service/internal/service"
	"github.com/sirupsen/logrus"
)

func main() {
	// Инициализация логгера
	setupLogger()

	logrus.Info("Запуск Subscription Service...")

	// Загрузка конфигурации
	cfg, err := config.Load()
	if err != nil {
		logrus.WithError(err).Fatal("Ошибка загрузки конфигурации")
	}

	logrus.WithFields(logrus.Fields{
		"server_port": cfg.Server.Port,
		"db_host":     cfg.Database.Host,
		"kafka_topic": cfg.Kafka.Topic,
	}).Info("Конфигурация успешно загружена")

	// Подключение к PostgreSQL
	db, err := database.NewPostgresDB(cfg.Database)
	if err != nil {
		logrus.WithError(err).Fatal("Ошибка подключения к PostgreSQL")
	}
	defer db.Close()

	// Запуск миграций
	if err := database.RunMigrations(cfg.Database, "file://migrations"); err != nil {
		logrus.WithError(err).Fatal("Ошибка выполнения миграций")
	}

	// Инициализация слоев приложения
	repo := postgres.NewSubscriptionRepo(db.DB)
	memCache := cache.NewMemoryCache(cfg.Cache.TTL)
	svc := service.NewSubscriptionService(repo, memCache)

	// Прогрев кеша данными из БД
	if cfg.Cache.Enabled {
		logrus.Info("Прогрев кеша...")
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()

		if err := svc.WarmupCache(ctx); err != nil {
			logrus.WithError(err).Warn("Ошибка прогрева кеша (продолжаем работу)")
		}
	}

	// Инициализация Kafka consumer
	kafkaConsumer, err := kafka.NewConsumer(cfg.Kafka, svc)
	if err != nil {
		logrus.WithError(err).Fatal("Ошибка инициализации Kafka consumer")
	}

	// Запуск Kafka consumer в отдельной горутине
	go func() {
		if err := kafkaConsumer.Start(); err != nil {
			logrus.WithError(err).Error("Ошибка запуска Kafka consumer")
		}
	}()

	// Настройка HTTP сервера
	router := httpHandler.SetupRouter(svc)
	server := &http.Server{
		Addr:         cfg.Server.GetServerAddress(),
		Handler:      router,
		ReadTimeout:  cfg.Server.ReadTimeout,
		WriteTimeout: cfg.Server.WriteTimeout,
		IdleTimeout:  time.Minute,
	}

	// Запуск HTTP сервера в отдельной горутине
	go func() {
		logrus.WithField("address", cfg.Server.GetServerAddress()).Info("HTTP сервер запущен")
		logrus.Info("Swagger UI доступен по адресу: http://localhost:8080/swagger/index.html")

		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logrus.WithError(err).Fatal("Ошибка запуска HTTP сервера")
		}
	}()

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logrus.Info("Получен сигнал завершения, начинаем graceful shutdown...")

	// Создаем контекст с таймаутом для shutdown
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), cfg.Server.ShutdownTimeout)
	defer shutdownCancel()

	// Останавливаем HTTP сервер
	logrus.Info("Остановка HTTP сервера...")
	if err := server.Shutdown(shutdownCtx); err != nil {
		logrus.WithError(err).Error("Ошибка остановки HTTP сервера")
	}

	// Останавливаем Kafka consumer
	logrus.Info("Остановка Kafka consumer...")
	if err := kafkaConsumer.Stop(); err != nil {
		logrus.WithError(err).Error("Ошибка остановки Kafka consumer")
	}

	// Закрываем соединение с БД
	logrus.Info("Закрытие соединения с БД...")
	if err := db.Close(); err != nil {
		logrus.WithError(err).Error("Ошибка закрытия соединения с БД")
	}

	logrus.Info("Приложение успешно остановлено")
}

// setupLogger настраивает формат и уровень логирования
func setupLogger() {
	// Формат логов (JSON для продакшена, Text для разработки)
	logFormat := os.Getenv("LOG_FORMAT")
	if logFormat == "json" {
		logrus.SetFormatter(&logrus.JSONFormatter{
			TimestampFormat: time.RFC3339,
			FieldMap: logrus.FieldMap{
				logrus.FieldKeyTime:  "timestamp",
				logrus.FieldKeyLevel: "level",
				logrus.FieldKeyMsg:   "message",
			},
		})
	} else {
		logrus.SetFormatter(&logrus.TextFormatter{
			FullTimestamp:   true,
			TimestampFormat: "2006-01-02 15:04:05",
		})
	}

	// Уровень логирования
	logLevel := os.Getenv("LOG_LEVEL")
	switch logLevel {
	case "debug":
		logrus.SetLevel(logrus.DebugLevel)
	case "info":
		logrus.SetLevel(logrus.InfoLevel)
	case "warn":
		logrus.SetLevel(logrus.WarnLevel)
	case "error":
		logrus.SetLevel(logrus.ErrorLevel)
	default:
		logrus.SetLevel(logrus.InfoLevel)
	}

	// Вывод в stdout (12 factor app)
	logrus.SetOutput(os.Stdout)

	logrus.WithField("level", logrus.GetLevel()).Info("Логгер настроен")
}

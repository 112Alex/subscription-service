package database

import (
	"fmt"

	"github.com/112Alex/subscription-service/internal/config"
	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file" // Драйвер для чтения миграций из файлов
	"github.com/sirupsen/logrus"
)

// MigrationManager управляет миграциями базы данных
type MigrationManager struct {
	migrate *migrate.Migrate
}

// NewMigrationManager создает новый менеджер миграций
// Принимает подключение к БД и путь к директории с миграциями
func NewMigrationManager(db *PostgresDB, migrationPath string) (*MigrationManager, error) {
	logrus.Info("Инициализация менеджера миграций...")

	// Создаем драйвер для PostgreSQL
	driver, err := postgres.WithInstance(db.DB, &postgres.Config{})
	if err != nil {
		return nil, fmt.Errorf("ошибка создания драйвера миграций: %w", err)
	}

	// Создаем экземпляр migrate
	m, err := migrate.NewWithDatabaseInstance(
		migrationPath,
		"postgres",
		driver,
	)
	if err != nil {
		return nil, fmt.Errorf("ошибка инициализации migrate: %w", err)
	}

	logrus.Info("Менеджер миграций успешно инициализирован")

	return &MigrationManager{migrate: m}, nil
}

// Up применяет все pending миграции
// Возвращает ошибку если миграции не удалось применить
func (mm *MigrationManager) Up() error {
	logrus.Info("Применение миграций...")

	err := mm.migrate.Up()
	if err != nil {
		// migrate.ErrNoChange не является ошибкой - значит все миграции уже применены
		if err == migrate.ErrNoChange {
			logrus.Info("Все миграции уже применены")
			return nil
		}
		return fmt.Errorf("ошибка применения миграций: %w", err)
	}

	logrus.Info("Миграции успешно применены")
	return nil
}

// Down откатывает последнюю миграцию
// Используется для отката изменений в БД
func (mm *MigrationManager) Down() error {
	logrus.Warn("Откат последней миграции...")

	err := mm.migrate.Down()
	if err != nil {
		if err == migrate.ErrNoChange {
			logrus.Info("Нет миграций для отката")
			return nil
		}
		return fmt.Errorf("ошибка отката миграции: %w", err)
	}

	logrus.Info("Миграция успешно откачена")
	return nil
}

// Version возвращает текущую версию схемы БД
func (mm *MigrationManager) Version() (uint, bool, error) {
	version, dirty, err := mm.migrate.Version()
	if err != nil {
		if err == migrate.ErrNilVersion {
			logrus.Info("База данных не инициализирована (нет версии)")
			return 0, false, nil
		}
		return 0, false, fmt.Errorf("ошибка получения версии: %w", err)
	}

	logrus.WithFields(logrus.Fields{
		"version": version,
		"dirty":   dirty,
	}).Info("Текущая версия схемы БД")

	return version, dirty, nil
}

// Force устанавливает версию миграции принудительно
// Используется для восстановления после ошибок миграции
func (mm *MigrationManager) Force(version int) error {
	logrus.WithField("version", version).Warn("Принудительная установка версии миграции")

	if err := mm.migrate.Force(version); err != nil {
		return fmt.Errorf("ошибка принудительной установки версии: %w", err)
	}

	logrus.Info("Версия миграции успешно установлена")
	return nil
}

// Close закрывает соединения менеджера миграций
func (mm *MigrationManager) Close() error {
	logrus.Debug("Закрытие менеджера миграций")
	sourceErr, dbErr := mm.migrate.Close()

	if sourceErr != nil {
		return fmt.Errorf("ошибка закрытия source: %w", sourceErr)
	}
	if dbErr != nil {
		return fmt.Errorf("ошибка закрытия database: %w", dbErr)
	}

	return nil
}

// RunMigrations запускает миграции при старте приложения
// Это удобная функция для использования в main.go
func RunMigrations(cfg config.DatabaseConfig, migrationPath string) error {
	// Создаем временное подключение к БД для миграций
	db, err := NewPostgresDB(cfg)
	if err != nil {
		return fmt.Errorf("ошибка подключения к БД для миграций: %w", err)
	}
	defer db.Close()

	// Создаем менеджер миграций
	mm, err := NewMigrationManager(db, migrationPath)
	if err != nil {
		return fmt.Errorf("ошибка создания менеджера миграций: %w", err)
	}
	defer mm.Close()

	// Получаем текущую версию
	version, dirty, err := mm.Version()
	if err != nil {
		logrus.WithError(err).Warn("Не удалось получить версию миграций")
	} else {
		logrus.WithFields(logrus.Fields{
			"version": version,
			"dirty":   dirty,
		}).Info("Текущее состояние миграций")
	}

	// Применяем миграции
	if err := mm.Up(); err != nil {
		return fmt.Errorf("ошибка выполнения миграций: %w", err)
	}

	// Логируем финальную версию
	version, _, err = mm.Version()
	if err == nil {
		logrus.WithField("version", version).Info("Миграции завершены, текущая версия")
	}

	return nil
}

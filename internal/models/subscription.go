package models

import (
	"database/sql"
	"fmt"
	"time"

	"github.com/google/uuid"
)

// Subscription представляет модель подписки пользователя
type Subscription struct {
	ID          uuid.UUID `json:"id" db:"id" example:"550e8400-e29b-41d4-a716-446655440000"`               // Уникальный идентификатор подписки
	ServiceName string    `json:"service_name" db:"service_name" example:"Yandex Plus"`                    // Название сервиса
	Price       int       `json:"price" db:"price" example:"400"`                                          // Стоимость в рублях (целое число)
	UserID      uuid.UUID `json:"user_id" db:"user_id" example:"60601fee-2bf1-4721-ae6f-7636e79a0cba"`     // ID пользователя
	StartDate   string    `json:"start_date" db:"start_date" example:"07-2025"`                            // Дата начала (MM-YYYY)
	EndDate     *string   `json:"end_date,omitempty" db:"end_date" swaggertype:"string" example:"12-2025"` // Дата окончания (опционально, MM-YYYY)
	CreatedAt   time.Time `json:"created_at" db:"created_at" example:"2025-10-20T21:00:00Z"`               // Время создания записи
	UpdatedAt   time.Time `json:"updated_at" db:"updated_at" example:"2025-10-20T21:00:00Z"`               // Время последнего обновления
}

// SubscriptionDB представляет модель подписки для работы с БД
// Используется внутри repository слоя
type SubscriptionDB struct {
	ID          uuid.UUID      `db:"id"`
	ServiceName string         `db:"service_name"`
	Price       int            `db:"price"`
	UserID      uuid.UUID      `db:"user_id"`
	StartDate   string         `db:"start_date"`
	EndDate     sql.NullString `db:"end_date"`
	CreatedAt   time.Time      `db:"created_at"`
	UpdatedAt   time.Time      `db:"updated_at"`
}

// CreateSubscriptionRequest представляет запрос на создание подписки
type CreateSubscriptionRequest struct {
	ServiceName string    `json:"service_name" validate:"required,min=1,max=255" example:"Yandex Plus"`       // Название сервиса (обязательно)
	Price       int       `json:"price" validate:"required,gte=0" example:"400"`                              // Стоимость (обязательно, >= 0)
	UserID      uuid.UUID `json:"user_id" validate:"required" example:"60601fee-2bf1-4721-ae6f-7636e79a0cba"` // ID пользователя (обязательно)
	StartDate   string    `json:"start_date" validate:"required,date_format" example:"07-2025"`               // Дата начала в формате MM-YYYY
	EndDate     *string   `json:"end_date,omitempty" validate:"omitempty,date_format" example:"12-2025"`      // Дата окончания (опционально)
}

// UpdateSubscriptionRequest представляет запрос на обновление подписки
type UpdateSubscriptionRequest struct {
	ServiceName *string `json:"service_name,omitempty" validate:"omitempty,min=1,max=255" example:"Netflix"` // Название сервиса
	Price       *int    `json:"price,omitempty" validate:"omitempty,gte=0" example:"500"`                    // Стоимость
	StartDate   *string `json:"start_date,omitempty" validate:"omitempty,date_format" example:"08-2025"`     // Дата начала
	EndDate     *string `json:"end_date,omitempty" validate:"omitempty,date_format" example:"01-2026"`       // Дата окончания
}

// ListSubscriptionsQuery представляет параметры для получения списка подписок
type ListSubscriptionsQuery struct {
	UserID      *uuid.UUID `json:"user_id,omitempty"`              // Фильтр по ID пользователя
	ServiceName *string    `json:"service_name,omitempty"`         // Фильтр по названию сервиса
	Limit       int        `json:"limit" validate:"gte=1,lte=100"` // Количество записей на странице
	Offset      int        `json:"offset" validate:"gte=0"`        // Смещение для пагинации
}

// CalculateCostQuery представляет параметры для подсчета стоимости подписок
type CalculateCostQuery struct {
	UserID      *uuid.UUID `json:"user_id,omitempty"`                                              // Фильтр по ID пользователя
	ServiceName *string    `json:"service_name,omitempty"`                                         // Фильтр по названию сервиса
	StartPeriod string     `json:"start_period" validate:"required,date_format" example:"01-2025"` // Начало периода (MM-YYYY)
	EndPeriod   string     `json:"end_period" validate:"required,date_format" example:"12-2025"`   // Конец периода (MM-YYYY)
}

// CostCalculationResponse представляет ответ с суммарной стоимостью подписок
type CostCalculationResponse struct {
	TotalCost   int            `json:"total_cost" example:"1200"`      // Суммарная стоимость
	Count       int            `json:"count" example:"3"`              // Количество подписок
	StartPeriod string         `json:"start_period" example:"01-2025"` // Начало периода
	EndPeriod   string         `json:"end_period" example:"12-2025"`   // Конец периода
	Filters     map[string]any `json:"filters,omitempty"`              // Примененные фильтры
}

// ListResponse представляет ответ со списком подписок и метаданными пагинации
type ListResponse struct {
	Subscriptions []Subscription `json:"subscriptions"`       // Список подписок
	Total         int            `json:"total" example:"100"` // Общее количество записей
	Limit         int            `json:"limit" example:"50"`  // Лимит на странице
	Offset        int            `json:"offset" example:"0"`  // Текущее смещение
}

// ErrorResponse представляет стандартный ответ с ошибкой
type ErrorResponse struct {
	Error   string `json:"error" example:"validation_error"`                       // Сообщение об ошибке
	Message string `json:"message,omitempty" example:"Некорректный формат данных"` // Дополнительное описание
	Code    int    `json:"code" example:"400"`                                     // HTTP код ошибки
}

// SuccessResponse представляет стандартный успешный ответ
type SuccessResponse struct {
	Message string `json:"message" example:"Операция выполнена успешно"` // Сообщение об успехе
	Data    any    `json:"data,omitempty"`                               // Данные ответа
}

// Validate проверяет корректность формата даты MM-YYYY
// Возвращает ошибку если формат некорректен
func ValidateDateFormat(date string) error {
	if len(date) != 7 {
		return fmt.Errorf("неверный формат даты: ожидается MM-YYYY, получено %s", date)
	}

	_, err := time.Parse("01-2006", date)
	if err != nil {
		return fmt.Errorf("неверный формат даты: %w", err)
	}

	return nil
}

// CompareDates сравнивает две даты в формате MM-YYYY
// Возвращает -1 если date1 < date2, 0 если равны, 1 если date1 > date2
func CompareDates(date1, date2 string) (int, error) {
	t1, err := time.Parse("01-2006", date1)
	if err != nil {
		return 0, fmt.Errorf("ошибка парсинга date1: %w", err)
	}

	t2, err := time.Parse("01-2006", date2)
	if err != nil {
		return 0, fmt.Errorf("ошибка парсинга date2: %w", err)
	}

	if t1.Before(t2) {
		return -1, nil
	} else if t1.After(t2) {
		return 1, nil
	}
	return 0, nil
}

// IsDateInRange проверяет находится ли дата в заданном диапазоне
// date, startPeriod, endPeriod должны быть в формате MM-YYYY
func IsDateInRange(date, startPeriod, endPeriod string) (bool, error) {
	cmpStart, err := CompareDates(date, startPeriod)
	if err != nil {
		return false, err
	}

	cmpEnd, err := CompareDates(date, endPeriod)
	if err != nil {
		return false, err
	}

	// Дата должна быть >= startPeriod и <= endPeriod
	return cmpStart >= 0 && cmpEnd <= 0, nil
}

// ToSubscription конвертирует CreateSubscriptionRequest в Subscription
func (r *CreateSubscriptionRequest) ToSubscription() *Subscription {
	sub := &Subscription{
		ID:          uuid.New(),
		ServiceName: r.ServiceName,
		Price:       r.Price,
		UserID:      r.UserID,
		StartDate:   r.StartDate,
		CreatedAt:   time.Now().UTC(),
		UpdatedAt:   time.Now().UTC(),
	}

	if r.EndDate != nil && *r.EndDate != "" {
		sub.EndDate = r.EndDate
	}

	return sub
}

// ToSubscriptionDB конвертирует Subscription в SubscriptionDB для работы с БД
func (s *Subscription) ToSubscriptionDB() *SubscriptionDB {
	db := &SubscriptionDB{
		ID:          s.ID,
		ServiceName: s.ServiceName,
		Price:       s.Price,
		UserID:      s.UserID,
		StartDate:   s.StartDate,
		CreatedAt:   s.CreatedAt,
		UpdatedAt:   s.UpdatedAt,
	}

	if s.EndDate != nil && *s.EndDate != "" {
		db.EndDate = sql.NullString{
			String: *s.EndDate,
			Valid:  true,
		}
	}

	return db
}

// FromSubscriptionDB конвертирует SubscriptionDB в Subscription
func FromSubscriptionDB(db *SubscriptionDB) *Subscription {
	sub := &Subscription{
		ID:          db.ID,
		ServiceName: db.ServiceName,
		Price:       db.Price,
		UserID:      db.UserID,
		StartDate:   db.StartDate,
		CreatedAt:   db.CreatedAt,
		UpdatedAt:   db.UpdatedAt,
	}

	if db.EndDate.Valid {
		sub.EndDate = &db.EndDate.String
	}

	return sub
}

package service

import (
	"context"
	"fmt"
	"time"

	"github.com/112Alex/subscription-service/internal/cache"
	"github.com/112Alex/subscription-service/internal/models"
	"github.com/112Alex/subscription-service/internal/repository"
	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
	"github.com/sirupsen/logrus"
)

// SubscriptionServiceImpl реализует интерфейс SubscriptionService
type SubscriptionServiceImpl struct {
	repo      repository.SubscriptionRepository
	cache     cache.Cache
	validator *validator.Validate
}

// NewSubscriptionService создает новый экземпляр сервиса подписок
func NewSubscriptionService(repo repository.SubscriptionRepository, cache cache.Cache) SubscriptionService {
	v := validator.New()

	// Регистрируем кастомную валидацию для формата даты MM-YYYY
	v.RegisterValidation("date_format", validateDateFormat)

	logrus.Info("Subscription service инициализирован")

	return &SubscriptionServiceImpl{
		repo:      repo,
		cache:     cache,
		validator: v,
	}
}

// validateDateFormat - кастомная функция валидации для формата даты MM-YYYY
func validateDateFormat(fl validator.FieldLevel) bool {
	date := fl.Field().String()
	if date == "" {
		return true // Пустая строка валидна для опциональных полей
	}
	return models.ValidateDateFormat(date) == nil
}

// Create создает новую подписку с валидацией данных
func (s *SubscriptionServiceImpl) Create(ctx context.Context, req *models.CreateSubscriptionRequest) (*models.Subscription, error) {
	logrus.WithFields(logrus.Fields{
		"user_id":      req.UserID,
		"service_name": req.ServiceName,
	}).Info("Создание новой подписки")

	// Валидация входных данных
	if err := s.validator.Struct(req); err != nil {
		logrus.WithError(err).Warn("Ошибка валидации данных создания подписки")
		return nil, fmt.Errorf("ошибка валидации: %w", err)
	}

	// Дополнительная валидация дат
	if err := models.ValidateDateFormat(req.StartDate); err != nil {
		return nil, fmt.Errorf("некорректный формат start_date: %w", err)
	}

	if req.EndDate != nil && *req.EndDate != "" {
		if err := models.ValidateDateFormat(*req.EndDate); err != nil {
			return nil, fmt.Errorf("некорректный формат end_date: %w", err)
		}

		// Проверяем что end_date >= start_date
		cmp, err := models.CompareDates(*req.EndDate, req.StartDate)
		if err != nil {
			return nil, fmt.Errorf("ошибка сравнения дат: %w", err)
		}
		if cmp < 0 {
			return nil, fmt.Errorf("end_date не может быть раньше start_date")
		}
	}

	// Конвертируем request в модель
	subscription := req.ToSubscription()

	// Сохраняем в БД
	if err := s.repo.Create(ctx, subscription); err != nil {
		logrus.WithError(err).Error("Ошибка создания подписки в БД")
		return nil, fmt.Errorf("ошибка создания подписки: %w", err)
	}

	// Сохраняем в кеш (write-through)
	s.cache.Set(subscription)

	logrus.WithField("subscription_id", subscription.ID).Info("Подписка успешно создана")
	return subscription, nil
}

// GetByID получает подписку по ID (сначала из кеша, затем из БД)
func (s *SubscriptionServiceImpl) GetByID(ctx context.Context, id uuid.UUID) (*models.Subscription, error) {
	logrus.WithField("subscription_id", id).Debug("Получение подписки")

	// Пытаемся получить из кеша (cache-aside pattern)
	if subscription, found := s.cache.Get(id); found {
		logrus.WithField("subscription_id", id).Debug("Подписка получена из кеша")
		return subscription, nil
	}

	// Если в кеше нет - получаем из БД
	subscription, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	// Сохраняем в кеш для последующих запросов
	s.cache.Set(subscription)

	logrus.WithField("subscription_id", id).Debug("Подписка получена из БД и кеширована")
	return subscription, nil
}

// Update обновляет подписку с валидацией
func (s *SubscriptionServiceImpl) Update(ctx context.Context, id uuid.UUID, req *models.UpdateSubscriptionRequest) (*models.Subscription, error) {
	logrus.WithField("subscription_id", id).Info("Обновление подписки")

	// Валидация входных данных
	if err := s.validator.Struct(req); err != nil {
		logrus.WithError(err).Warn("Ошибка валидации данных обновления подписки")
		return nil, fmt.Errorf("ошибка валидации: %w", err)
	}

	// Валидация форматов дат если они указаны
	if req.StartDate != nil {
		if err := models.ValidateDateFormat(*req.StartDate); err != nil {
			return nil, fmt.Errorf("некорректный формат start_date: %w", err)
		}
	}

	if req.EndDate != nil && *req.EndDate != "" {
		if err := models.ValidateDateFormat(*req.EndDate); err != nil {
			return nil, fmt.Errorf("некорректный формат end_date: %w", err)
		}
	}

	// Если обновляются обе даты, проверяем их соотношение
	if req.StartDate != nil && req.EndDate != nil && *req.EndDate != "" {
		cmp, err := models.CompareDates(*req.EndDate, *req.StartDate)
		if err != nil {
			return nil, fmt.Errorf("ошибка сравнения дат: %w", err)
		}
		if cmp < 0 {
			return nil, fmt.Errorf("end_date не может быть раньше start_date")
		}
	}

	// Обновляем в БД
	subscription, err := s.repo.Update(ctx, id, req)
	if err != nil {
		logrus.WithError(err).Error("Ошибка обновления подписки в БД")
		return nil, fmt.Errorf("ошибка обновления подписки: %w", err)
	}

	// Обновляем кеш (write-through)
	s.cache.Set(subscription)

	logrus.WithField("subscription_id", id).Info("Подписка успешно обновлена")
	return subscription, nil
}

// Delete удаляет подписку
func (s *SubscriptionServiceImpl) Delete(ctx context.Context, id uuid.UUID) error {
	logrus.WithField("subscription_id", id).Info("Удаление подписки")

	// Удаляем из БД
	if err := s.repo.Delete(ctx, id); err != nil {
		logrus.WithError(err).Error("Ошибка удаления подписки из БД")
		return fmt.Errorf("ошибка удаления подписки: %w", err)
	}

	// Инвалидируем кеш
	s.cache.Delete(id)

	logrus.WithField("subscription_id", id).Info("Подписка успешно удалена")
	return nil
}

// List получает список подписок с фильтрацией и пагинацией
func (s *SubscriptionServiceImpl) List(ctx context.Context, query models.ListSubscriptionsQuery) (*models.ListResponse, error) {
	logrus.WithFields(logrus.Fields{
		"user_id":      query.UserID,
		"service_name": query.ServiceName,
		"limit":        query.Limit,
		"offset":       query.Offset,
	}).Debug("Получение списка подписок")

	// Устанавливаем значения по умолчанию для пагинации
	if query.Limit <= 0 {
		query.Limit = 50 // Значение по умолчанию
	}
	if query.Limit > 100 {
		query.Limit = 100 // Максимальное значение
	}
	if query.Offset < 0 {
		query.Offset = 0
	}

	// Валидация запроса
	if err := s.validator.Struct(query); err != nil {
		return nil, fmt.Errorf("ошибка валидации параметров запроса: %w", err)
	}

	// Получаем данные из БД (не используем кеш для списков, т.к. сложно инвалидировать)
	subscriptions, total, err := s.repo.List(ctx, query)
	if err != nil {
		logrus.WithError(err).Error("Ошибка получения списка подписок")
		return nil, fmt.Errorf("ошибка получения списка подписок: %w", err)
	}

	response := &models.ListResponse{
		Subscriptions: subscriptions,
		Total:         total,
		Limit:         query.Limit,
		Offset:        query.Offset,
	}

	logrus.WithFields(logrus.Fields{
		"count": len(subscriptions),
		"total": total,
	}).Debug("Список подписок успешно получен")

	return response, nil
}

// CalculateCost вычисляет суммарную стоимость подписок за период с фильтрами
func (s *SubscriptionServiceImpl) CalculateCost(ctx context.Context, query models.CalculateCostQuery) (*models.CostCalculationResponse, error) {
	logrus.WithFields(logrus.Fields{
		"user_id":      query.UserID,
		"service_name": query.ServiceName,
		"start_period": query.StartPeriod,
		"end_period":   query.EndPeriod,
	}).Info("Вычисление стоимости подписок")

	// Валидация запроса
	if err := s.validator.Struct(query); err != nil {
		return nil, fmt.Errorf("ошибка валидации параметров запроса: %w", err)
	}

	// Валидация формата дат
	if err := models.ValidateDateFormat(query.StartPeriod); err != nil {
		return nil, fmt.Errorf("некорректный формат start_period: %w", err)
	}
	if err := models.ValidateDateFormat(query.EndPeriod); err != nil {
		return nil, fmt.Errorf("некорректный формат end_period: %w", err)
	}

	// Проверяем что end_period >= start_period
	cmp, err := models.CompareDates(query.EndPeriod, query.StartPeriod)
	if err != nil {
		return nil, fmt.Errorf("ошибка сравнения периодов: %w", err)
	}
	if cmp < 0 {
		return nil, fmt.Errorf("end_period не может быть раньше start_period")
	}

	// Вычисляем стоимость
	totalCost, count, err := s.repo.CalculateCost(ctx, query)
	if err != nil {
		logrus.WithError(err).Error("Ошибка вычисления стоимости подписок")
		return nil, fmt.Errorf("ошибка вычисления стоимости: %w", err)
	}

	// Формируем информацию о примененных фильтрах
	filters := make(map[string]interface{})
	if query.UserID != nil {
		filters["user_id"] = query.UserID.String()
	}
	if query.ServiceName != nil {
		filters["service_name"] = *query.ServiceName
	}

	response := &models.CostCalculationResponse{
		TotalCost:   totalCost,
		Count:       count,
		StartPeriod: query.StartPeriod,
		EndPeriod:   query.EndPeriod,
		Filters:     filters,
	}

	logrus.WithFields(logrus.Fields{
		"total_cost": totalCost,
		"count":      count,
	}).Info("Стоимость подписок успешно вычислена")

	return response, nil
}

// WarmupCache прогревает кеш данными из БД при старте приложения
func (s *SubscriptionServiceImpl) WarmupCache(ctx context.Context) error {
	logrus.Info("Начало прогрева кеша")

	startTime := time.Now()

	// Получаем все подписки из БД
	subscriptions, err := s.repo.GetAll(ctx)
	if err != nil {
		logrus.WithError(err).Error("Ошибка получения данных для прогрева кеша")
		return fmt.Errorf("ошибка прогрева кеша: %w", err)
	}

	// Загружаем в кеш
	s.cache.Warmup(subscriptions)

	duration := time.Since(startTime)
	logrus.WithFields(logrus.Fields{
		"count":    len(subscriptions),
		"duration": duration,
	}).Info("Кеш успешно прогрет")

	return nil
}

// GetCacheStats возвращает статистику использования кеша
func (s *SubscriptionServiceImpl) GetCacheStats() map[string]interface{} {
	// Проверяем поддерживает ли кеш статистику
	if cacheWithStats, ok := s.cache.(interface{ GetStats() map[string]interface{} }); ok {
		return cacheWithStats.GetStats()
	}

	// Возвращаем базовую статистику
	return map[string]interface{}{
		"total_items": s.cache.Len(),
	}
}

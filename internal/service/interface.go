package service

import (
	"context"

	"github.com/112Alex/subscription-service/internal/models"
	"github.com/google/uuid"
)

// SubscriptionService определяет интерфейс бизнес-логики для работы с подписками
// Координирует взаимодействие между repository, cache и содержит валидацию
type SubscriptionService interface {
	// Create создает новую подписку с валидацией
	Create(ctx context.Context, req *models.CreateSubscriptionRequest) (*models.Subscription, error)

	// GetByID получает подписку по ID (сначала из кеша, затем из БД)
	GetByID(ctx context.Context, id uuid.UUID) (*models.Subscription, error)

	// Update обновляет подписку с валидацией
	Update(ctx context.Context, id uuid.UUID, req *models.UpdateSubscriptionRequest) (*models.Subscription, error)

	// Delete удаляет подписку
	Delete(ctx context.Context, id uuid.UUID) error

	// List получает список подписок с фильтрацией и пагинацией
	List(ctx context.Context, query models.ListSubscriptionsQuery) (*models.ListResponse, error)

	// CalculateCost вычисляет суммарную стоимость подписок за период
	CalculateCost(ctx context.Context, query models.CalculateCostQuery) (*models.CostCalculationResponse, error)

	// WarmupCache прогревает кеш данными из БД
	WarmupCache(ctx context.Context) error

	// GetCacheStats возвращает статистику кеша
	GetCacheStats() map[string]interface{}
}

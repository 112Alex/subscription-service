package repository

import (
	"context"

	"github.com/112Alex/subscription-service/internal/models"
	"github.com/google/uuid"
)

// SubscriptionRepository определяет интерфейс для работы с подписками в БД
// Это позволяет легко менять реализацию (например, для тестирования)
type SubscriptionRepository interface {
	// Create создает новую подписку в БД
	Create(ctx context.Context, subscription *models.Subscription) error

	// GetByID получает подписку по ID
	GetByID(ctx context.Context, id uuid.UUID) (*models.Subscription, error)

	// Update обновляет существующую подписку
	Update(ctx context.Context, id uuid.UUID, req *models.UpdateSubscriptionRequest) (*models.Subscription, error)

	// Delete удаляет подписку по ID
	Delete(ctx context.Context, id uuid.UUID) error

	// List получает список подписок с фильтрацией и пагинацией
	List(ctx context.Context, query models.ListSubscriptionsQuery) ([]models.Subscription, int, error)

	// CalculateCost вычисляет суммарную стоимость подписок за период с фильтрами
	CalculateCost(ctx context.Context, query models.CalculateCostQuery) (int, int, error)

	// GetAll получает все подписки (для прогрева кеша)
	GetAll(ctx context.Context) ([]models.Subscription, error)
}

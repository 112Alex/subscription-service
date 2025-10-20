package cache

import (
	"github.com/112Alex/subscription-service/internal/models"
	"github.com/google/uuid"
)

// Cache определяет интерфейс для кеширования подписок в памяти
// Используется для ускорения доступа к часто запрашиваемым данным
type Cache interface {
	// Set сохраняет подписку в кеш
	Set(subscription *models.Subscription)

	// Get получает подписку из кеша по ID
	Get(id uuid.UUID) (*models.Subscription, bool)

	// Delete удаляет подписку из кеша
	Delete(id uuid.UUID)

	// Clear очищает весь кеш
	Clear()

	// GetAll возвращает все подписки из кеша
	GetAll() []models.Subscription

	// Len возвращает количество элементов в кеше
	Len() int

	// Warmup прогревает кеш данными из БД
	Warmup(subscriptions []models.Subscription)
}

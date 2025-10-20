package cache

import (
	"sync"
	"time"

	"github.com/112Alex/subscription-service/internal/models"
	"github.com/google/uuid"
	"github.com/sirupsen/logrus"
)

// cacheItem представляет элемент кеша с временем истечения
type cacheItem struct {
	subscription *models.Subscription
	expireAt     time.Time
}

// MemoryCache реализует интерфейс Cache используя sync.Map для thread-safe доступа
type MemoryCache struct {
	data sync.Map      // Thread-safe map для хранения данных
	ttl  time.Duration // Время жизни элементов в кеше
	mu   sync.RWMutex  // Mutex для операций требующих синхронизации
}

// NewMemoryCache создает новый экземпляр in-memory кеша
// Принимает TTL (time to live) для элементов кеша
func NewMemoryCache(ttl time.Duration) Cache {
	cache := &MemoryCache{
		ttl: ttl,
	}

	// Запускаем фоновую горутину для очистки устаревших элементов
	go cache.cleanupExpired()

	logrus.WithField("ttl", ttl).Info("Memory cache инициализирован")
	return cache
}

// Set сохраняет подписку в кеш с временем истечения
func (c *MemoryCache) Set(subscription *models.Subscription) {
	if subscription == nil {
		logrus.Warn("Попытка сохранить nil подписку в кеш")
		return
	}

	item := cacheItem{
		subscription: subscription,
		expireAt:     time.Now().Add(c.ttl),
	}

	c.data.Store(subscription.ID, item)

	logrus.WithFields(logrus.Fields{
		"subscription_id": subscription.ID,
		"expire_at":       item.expireAt,
	}).Debug("Подписка добавлена в кеш")
}

// Get получает подписку из кеша по ID
// Возвращает подписку и true если найдена, nil и false если не найдена или истекла
func (c *MemoryCache) Get(id uuid.UUID) (*models.Subscription, bool) {
	value, exists := c.data.Load(id)
	if !exists {
		logrus.WithField("subscription_id", id).Debug("Подписка не найдена в кеше (cache miss)")
		return nil, false
	}

	item, ok := value.(cacheItem)
	if !ok {
		logrus.WithField("subscription_id", id).Error("Некорректный тип данных в кеше")
		c.data.Delete(id)
		return nil, false
	}

	// Проверяем не истек ли TTL
	if time.Now().After(item.expireAt) {
		logrus.WithField("subscription_id", id).Debug("Подписка в кеше устарела, удаляем")
		c.data.Delete(id)
		return nil, false
	}

	logrus.WithField("subscription_id", id).Debug("Подписка найдена в кеше (cache hit)")
	return item.subscription, true
}

// Delete удаляет подписку из кеша по ID
func (c *MemoryCache) Delete(id uuid.UUID) {
	c.data.Delete(id)
	logrus.WithField("subscription_id", id).Debug("Подписка удалена из кеша")
}

// Clear очищает весь кеш
func (c *MemoryCache) Clear() {
	logrus.Info("Очистка всего кеша")

	count := 0
	c.data.Range(func(key, value interface{}) bool {
		c.data.Delete(key)
		count++
		return true
	})

	logrus.WithField("deleted_count", count).Info("Кеш полностью очищен")
}

// GetAll возвращает все активные подписки из кеша
// Фильтрует устаревшие элементы
func (c *MemoryCache) GetAll() []models.Subscription {
	subscriptions := []models.Subscription{}
	now := time.Now()

	c.data.Range(func(key, value interface{}) bool {
		item, ok := value.(cacheItem)
		if !ok {
			return true
		}

		// Пропускаем устаревшие элементы
		if now.After(item.expireAt) {
			c.data.Delete(key)
			return true
		}

		subscriptions = append(subscriptions, *item.subscription)
		return true
	})

	logrus.WithField("count", len(subscriptions)).Debug("Получены все подписки из кеша")
	return subscriptions
}

// Len возвращает количество элементов в кеше (включая устаревшие)
func (c *MemoryCache) Len() int {
	count := 0
	c.data.Range(func(key, value interface{}) bool {
		count++
		return true
	})
	return count
}

// Warmup прогревает кеш данными из БД
// Используется при старте приложения для заполнения кеша
func (c *MemoryCache) Warmup(subscriptions []models.Subscription) {
	logrus.WithField("count", len(subscriptions)).Info("Начало прогрева кеша")

	startTime := time.Now()
	for i := range subscriptions {
		c.Set(&subscriptions[i])
	}

	duration := time.Since(startTime)
	logrus.WithFields(logrus.Fields{
		"count":    len(subscriptions),
		"duration": duration,
	}).Info("Кеш успешно прогрет")
}

// cleanupExpired периодически удаляет устаревшие элементы из кеша
// Запускается в отдельной горутине
func (c *MemoryCache) cleanupExpired() {
	ticker := time.NewTicker(time.Minute * 5) // Проверка каждые 5 минут
	defer ticker.Stop()

	for range ticker.C {
		c.performCleanup()
	}
}

// performCleanup выполняет актуальную очистку устаревших элементов
func (c *MemoryCache) performCleanup() {
	now := time.Now()
	deletedCount := 0

	logrus.Debug("Начало очистки устаревших элементов кеша")

	c.data.Range(func(key, value interface{}) bool {
		item, ok := value.(cacheItem)
		if !ok {
			c.data.Delete(key)
			deletedCount++
			return true
		}

		if now.After(item.expireAt) {
			c.data.Delete(key)
			deletedCount++
		}

		return true
	})

	if deletedCount > 0 {
		logrus.WithFields(logrus.Fields{
			"deleted_count": deletedCount,
			"remaining":     c.Len(),
		}).Info("Очистка устаревших элементов кеша завершена")
	}
}

// GetStats возвращает статистику кеша
func (c *MemoryCache) GetStats() map[string]interface{} {
	totalCount := 0
	expiredCount := 0
	now := time.Now()

	c.data.Range(func(key, value interface{}) bool {
		totalCount++
		item, ok := value.(cacheItem)
		if ok && now.After(item.expireAt) {
			expiredCount++
		}
		return true
	})

	stats := map[string]interface{}{
		"total_items":   totalCount,
		"active_items":  totalCount - expiredCount,
		"expired_items": expiredCount,
		"ttl":           c.ttl.String(),
	}

	return stats
}

// InvalidateByUserID удаляет из кеша все подписки конкретного пользователя
// Полезно при массовых операциях над подписками пользователя
func (c *MemoryCache) InvalidateByUserID(userID uuid.UUID) {
	deletedCount := 0

	c.data.Range(func(key, value interface{}) bool {
		item, ok := value.(cacheItem)
		if !ok {
			return true
		}

		if item.subscription.UserID == userID {
			c.data.Delete(key)
			deletedCount++
		}

		return true
	})

	logrus.WithFields(logrus.Fields{
		"user_id":       userID,
		"deleted_count": deletedCount,
	}).Debug("Инвалидирован кеш для пользователя")
}

// InvalidateByServiceName удаляет из кеша все подписки на конкретный сервис
// Полезно при изменении данных о сервисе
func (c *MemoryCache) InvalidateByServiceName(serviceName string) {
	deletedCount := 0

	c.data.Range(func(key, value interface{}) bool {
		item, ok := value.(cacheItem)
		if !ok {
			return true
		}

		if item.subscription.ServiceName == serviceName {
			c.data.Delete(key)
			deletedCount++
		}

		return true
	})

	logrus.WithFields(logrus.Fields{
		"service_name":  serviceName,
		"deleted_count": deletedCount,
	}).Debug("Инвалидирован кеш для сервиса")
}

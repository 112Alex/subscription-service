package kafka

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/112Alex/subscription-service/internal/config"
	"github.com/112Alex/subscription-service/internal/models"
	"github.com/112Alex/subscription-service/internal/service"
	"github.com/IBM/sarama"
	"github.com/sirupsen/logrus"
)

// Consumer представляет Kafka consumer для обработки сообщений о подписках
type Consumer struct {
	consumerGroup sarama.ConsumerGroup
	service       service.SubscriptionService
	config        config.KafkaConfig
	ready         chan bool
	ctx           context.Context
	cancel        context.CancelFunc
	wg            sync.WaitGroup
}

// NewConsumer создает новый экземпляр Kafka consumer
func NewConsumer(cfg config.KafkaConfig, svc service.SubscriptionService) (*Consumer, error) {
	logrus.Info("Инициализация Kafka consumer")

	// Конфигурация Sarama
	saramaConfig := sarama.NewConfig()
	saramaConfig.Version = sarama.V3_0_0_0 // Версия Kafka
	saramaConfig.Consumer.Group.Rebalance.Strategy = sarama.NewBalanceStrategyRoundRobin()
	saramaConfig.Consumer.Offsets.Initial = sarama.OffsetOldest // Читаем с начала если offset не найден

	// Настройки для надежности
	saramaConfig.Consumer.Return.Errors = true
	saramaConfig.Consumer.MaxProcessingTime = 30 * time.Second

	// Настройки session и heartbeat для отказоустойчивости
	saramaConfig.Consumer.Group.Session.Timeout = 20 * time.Second
	saramaConfig.Consumer.Group.Heartbeat.Interval = 6 * time.Second

	logrus.WithFields(logrus.Fields{
		"brokers":  cfg.Brokers,
		"group_id": cfg.GroupID,
		"topic":    cfg.Topic,
	}).Debug("Параметры подключения Kafka consumer")

	// Создаем consumer group
	consumerGroup, err := sarama.NewConsumerGroup(cfg.Brokers, cfg.GroupID, saramaConfig)
	if err != nil {
		logrus.WithError(err).Error("Ошибка создания Kafka consumer group")
		return nil, fmt.Errorf("ошибка создания consumer group: %w", err)
	}

	ctx, cancel := context.WithCancel(context.Background())

	consumer := &Consumer{
		consumerGroup: consumerGroup,
		service:       svc,
		config:        cfg,
		ready:         make(chan bool),
		ctx:           ctx,
		cancel:        cancel,
	}

	logrus.Info("Kafka consumer успешно инициализирован")
	return consumer, nil
}

// Start запускает consumer для чтения сообщений из Kafka
func (c *Consumer) Start() error {
	logrus.Info("Запуск Kafka consumer")

	c.wg.Add(1)
	go func() {
		defer c.wg.Done()
		for {
			// Проверяем контекст на отмену
			if c.ctx.Err() != nil {
				logrus.Info("Kafka consumer остановлен по контексту")
				return
			}

			// Consume начинает чтение сообщений
			if err := c.consumerGroup.Consume(c.ctx, []string{c.config.Topic}, c); err != nil {
				logrus.WithError(err).Error("Ошибка при чтении из Kafka")
				time.Sleep(5 * time.Second) // Пауза перед повторной попыткой
				continue
			}

			// Проверяем контекст еще раз после Consume
			if c.ctx.Err() != nil {
				return
			}

			c.ready = make(chan bool) // Сбрасываем канал готовности для rebalance
		}
	}()

	// Запускаем обработчик ошибок
	c.wg.Add(1)
	go func() {
		defer c.wg.Done()
		for err := range c.consumerGroup.Errors() {
			logrus.WithError(err).Error("Ошибка Kafka consumer group")
		}
	}()

	// Ждем пока consumer будет готов
	<-c.ready
	logrus.Info("Kafka consumer успешно запущен и готов к обработке сообщений")

	return nil
}

// Stop останавливает consumer gracefully
func (c *Consumer) Stop() error {
	logrus.Info("Остановка Kafka consumer")

	c.cancel() // Отменяем контекст

	// Закрываем consumer group
	if err := c.consumerGroup.Close(); err != nil {
		logrus.WithError(err).Error("Ошибка закрытия Kafka consumer group")
		return fmt.Errorf("ошибка закрытия consumer group: %w", err)
	}

	// Ждем завершения всех горутин
	c.wg.Wait()

	logrus.Info("Kafka consumer успешно остановлен")
	return nil
}

// Setup вызывается перед началом обработки сообщений (часть интерфейса ConsumerGroupHandler)
func (c *Consumer) Setup(sarama.ConsumerGroupSession) error {
	logrus.Debug("Kafka consumer setup вызван")
	close(c.ready) // Сигнализируем что consumer готов
	return nil
}

// Cleanup вызывается после завершения обработки сообщений (часть интерфейса ConsumerGroupHandler)
func (c *Consumer) Cleanup(sarama.ConsumerGroupSession) error {
	logrus.Debug("Kafka consumer cleanup вызван")
	return nil
}

// ConsumeClaim обрабатывает сообщения из партиции (часть интерфейса ConsumerGroupHandler)
func (c *Consumer) ConsumeClaim(session sarama.ConsumerGroupSession, claim sarama.ConsumerGroupClaim) error {
	logrus.WithFields(logrus.Fields{
		"topic":     claim.Topic(),
		"partition": claim.Partition(),
		"offset":    claim.InitialOffset(),
	}).Info("Начало обработки партиции Kafka")

	// Обрабатываем сообщения из канала
	for {
		select {
		case message := <-claim.Messages():
			if message == nil {
				return nil
			}

			// Обрабатываем сообщение
			if err := c.processMessage(session.Context(), message); err != nil {
				logrus.WithFields(logrus.Fields{
					"topic":     message.Topic,
					"partition": message.Partition,
					"offset":    message.Offset,
					"error":     err,
				}).Error("Ошибка обработки сообщения из Kafka")

				// В продакшене здесь можно отправить в DLQ (Dead Letter Queue)
				// Для демо просто логируем и продолжаем
			}

			// Маркируем сообщение как обработанное
			session.MarkMessage(message, "")

			logrus.WithFields(logrus.Fields{
				"topic":     message.Topic,
				"partition": message.Partition,
				"offset":    message.Offset,
			}).Debug("Сообщение успешно обработано и помечено")

		case <-session.Context().Done():
			logrus.Info("Контекст сессии отменен, завершаем обработку")
			return nil
		}
	}
}

// processMessage обрабатывает одно сообщение из Kafka
func (c *Consumer) processMessage(ctx context.Context, message *sarama.ConsumerMessage) error {
	logrus.WithFields(logrus.Fields{
		"offset":    message.Offset,
		"partition": message.Partition,
		"timestamp": message.Timestamp,
	}).Debug("Обработка сообщения из Kafka")

	// Парсим JSON сообщение
	var req models.CreateSubscriptionRequest
	if err := json.Unmarshal(message.Value, &req); err != nil {
		logrus.WithError(err).Error("Ошибка парсинга JSON из Kafka сообщения")
		return fmt.Errorf("ошибка парсинга JSON: %w", err)
	}

	logrus.WithFields(logrus.Fields{
		"user_id":      req.UserID,
		"service_name": req.ServiceName,
		"price":        req.Price,
		"start_date":   req.StartDate,
	}).Info("Получена подписка из Kafka")

	// Создаем контекст с таймаутом для обработки
	processCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	// Создаем подписку через сервис
	subscription, err := c.service.Create(processCtx, &req)
	if err != nil {
		logrus.WithError(err).Error("Ошибка создания подписки из Kafka сообщения")
		return fmt.Errorf("ошибка создания подписки: %w", err)
	}

	logrus.WithFields(logrus.Fields{
		"subscription_id": subscription.ID,
		"kafka_offset":    message.Offset,
	}).Info("Подписка из Kafka успешно создана")

	return nil
}

// IsReady проверяет готов ли consumer к обработке сообщений
func (c *Consumer) IsReady() bool {
	select {
	case <-c.ready:
		return true
	default:
		return false
	}
}

// GetStats возвращает статистику consumer
func (c *Consumer) GetStats() map[string]interface{} {
	return map[string]interface{}{
		"group_id": c.config.GroupID,
		"topic":    c.config.Topic,
		"brokers":  c.config.Brokers,
		"ready":    c.IsReady(),
	}
}

// HealthCheck проверяет работоспособность Kafka consumer
func (c *Consumer) HealthCheck() error {
	// Проверяем что consumer group не закрыт
	select {
	case <-c.ctx.Done():
		return fmt.Errorf("kafka consumer остановлен")
	default:
	}

	// Проверяем что готов к обработке
	if !c.IsReady() {
		return fmt.Errorf("kafka consumer не готов")
	}

	return nil
}

// createDummyMessage - вспомогательная функция для тестирования (не используется в продакшене)
// Позволяет отправить тестовое сообщение в Kafka для проверки работы consumer
func CreateDummyMessage(cfg config.KafkaConfig, req *models.CreateSubscriptionRequest) error {
	logrus.Info("Создание тестового сообщения в Kafka")

	// Конфигурация producer
	producerConfig := sarama.NewConfig()
	producerConfig.Producer.Return.Successes = true
	producerConfig.Producer.RequiredAcks = sarama.WaitForAll
	producerConfig.Producer.Retry.Max = 3

	// Создаем producer
	producer, err := sarama.NewSyncProducer(cfg.Brokers, producerConfig)
	if err != nil {
		return fmt.Errorf("ошибка создания producer: %w", err)
	}
	defer producer.Close()

	// Сериализуем в JSON
	jsonData, err := json.Marshal(req)
	if err != nil {
		return fmt.Errorf("ошибка сериализации в JSON: %w", err)
	}

	// Создаем сообщение
	message := &sarama.ProducerMessage{
		Topic: cfg.Topic,
		Value: sarama.ByteEncoder(jsonData),
	}

	// Отправляем сообщение
	partition, offset, err := producer.SendMessage(message)
	if err != nil {
		return fmt.Errorf("ошибка отправки сообщения: %w", err)
	}

	logrus.WithFields(logrus.Fields{
		"partition": partition,
		"offset":    offset,
	}).Info("Тестовое сообщение успешно отправлено в Kafka")

	return nil
}

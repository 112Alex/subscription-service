package postgres

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/112Alex/subscription-service/internal/models"
	"github.com/112Alex/subscription-service/internal/repository"
	"github.com/google/uuid"
	"github.com/sirupsen/logrus"
)

// SubscriptionRepo реализует интерфейс repository.SubscriptionRepository для PostgreSQL
type SubscriptionRepo struct {
	db *sql.DB
}

// NewSubscriptionRepo создает новый экземпляр репозитория подписок
func NewSubscriptionRepo(db *sql.DB) repository.SubscriptionRepository {
	return &SubscriptionRepo{db: db}
}

// Create создает новую подписку в БД
func (r *SubscriptionRepo) Create(ctx context.Context, subscription *models.Subscription) error {
	query := `
        INSERT INTO subscriptions (id, service_name, price, user_id, start_date, end_date, created_at, updated_at)
        VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
    `

	logrus.WithFields(logrus.Fields{
		"subscription_id": subscription.ID,
		"user_id":         subscription.UserID,
		"service_name":    subscription.ServiceName,
	}).Debug("Создание подписки в БД")

	// Конвертируем в DB модель
	dbModel := subscription.ToSubscriptionDB()

	_, err := r.db.ExecContext(
		ctx,
		query,
		dbModel.ID,
		dbModel.ServiceName,
		dbModel.Price,
		dbModel.UserID,
		dbModel.StartDate,
		dbModel.EndDate,
		dbModel.CreatedAt,
		dbModel.UpdatedAt,
	)

	if err != nil {
		logrus.WithError(err).Error("Ошибка создания подписки в БД")
		return fmt.Errorf("ошибка создания подписки: %w", err)
	}

	logrus.WithField("subscription_id", subscription.ID).Info("Подписка успешно создана")
	return nil
}

// GetByID получает подписку по ID из БД
func (r *SubscriptionRepo) GetByID(ctx context.Context, id uuid.UUID) (*models.Subscription, error) {
	query := `
        SELECT id, service_name, price, user_id, start_date, end_date, created_at, updated_at
        FROM subscriptions
        WHERE id = $1
    `

	logrus.WithField("subscription_id", id).Debug("Получение подписки из БД")

	var dbModel models.SubscriptionDB
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&dbModel.ID,
		&dbModel.ServiceName,
		&dbModel.Price,
		&dbModel.UserID,
		&dbModel.StartDate,
		&dbModel.EndDate,
		&dbModel.CreatedAt,
		&dbModel.UpdatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			logrus.WithField("subscription_id", id).Warn("Подписка не найдена")
			return nil, fmt.Errorf("подписка с id %s не найдена", id)
		}
		logrus.WithError(err).Error("Ошибка получения подписки из БД")
		return nil, fmt.Errorf("ошибка получения подписки: %w", err)
	}

	subscription := models.FromSubscriptionDB(&dbModel)
	logrus.WithField("subscription_id", id).Debug("Подписка успешно получена")
	return subscription, nil
}

// Update обновляет существующую подписку в БД
func (r *SubscriptionRepo) Update(ctx context.Context, id uuid.UUID, req *models.UpdateSubscriptionRequest) (*models.Subscription, error) {
	logrus.WithField("subscription_id", id).Debug("Обновление подписки в БД")

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("ошибка начала транзакции: %w", err)
	}
	defer tx.Rollback()

	var exists bool
	checkQuery := `SELECT EXISTS(SELECT 1 FROM subscriptions WHERE id = $1)`
	err = tx.QueryRowContext(ctx, checkQuery, id).Scan(&exists)
	if err != nil {
		return nil, fmt.Errorf("ошибка проверки существования подписки: %w", err)
	}
	if !exists {
		return nil, fmt.Errorf("подписка с id %s не найдена", id)
	}

	updates := []string{}
	args := []interface{}{}
	argID := 1

	if req.ServiceName != nil {
		updates = append(updates, fmt.Sprintf("service_name = $%d", argID))
		args = append(args, *req.ServiceName)
		argID++
	}
	if req.Price != nil {
		updates = append(updates, fmt.Sprintf("price = $%d", argID))
		args = append(args, *req.Price)
		argID++
	}
	if req.StartDate != nil {
		updates = append(updates, fmt.Sprintf("start_date = $%d", argID))
		args = append(args, *req.StartDate)
		argID++
	}
	if req.EndDate != nil {
		updates = append(updates, fmt.Sprintf("end_date = $%d", argID))
		args = append(args, *req.EndDate)
		argID++
	}

	updates = append(updates, fmt.Sprintf("updated_at = $%d", argID))
	args = append(args, time.Now().UTC())
	argID++

	args = append(args, id)

	query := fmt.Sprintf(
		"UPDATE subscriptions SET %s WHERE id = $%d RETURNING id, service_name, price, user_id, start_date, end_date, created_at, updated_at",
		strings.Join(updates, ", "),
		argID,
	)

	var dbModel models.SubscriptionDB
	err = tx.QueryRowContext(ctx, query, args...).Scan(
		&dbModel.ID,
		&dbModel.ServiceName,
		&dbModel.Price,
		&dbModel.UserID,
		&dbModel.StartDate,
		&dbModel.EndDate,
		&dbModel.CreatedAt,
		&dbModel.UpdatedAt,
	)

	if err != nil {
		logrus.WithError(err).Error("Ошибка обновления подписки")
		return nil, fmt.Errorf("ошибка обновления подписки: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("ошибка фиксации транзакции: %w", err)
	}

	subscription := models.FromSubscriptionDB(&dbModel)
	logrus.WithField("subscription_id", id).Info("Подписка успешно обновлена")
	return subscription, nil
}

// Delete удаляет подписку из БД по ID
func (r *SubscriptionRepo) Delete(ctx context.Context, id uuid.UUID) error {
	query := `DELETE FROM subscriptions WHERE id = $1`

	logrus.WithField("subscription_id", id).Debug("Удаление подписки из БД")

	result, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		logrus.WithError(err).Error("Ошибка удаления подписки")
		return fmt.Errorf("ошибка удаления подписки: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("ошибка получения количества удаленных записей: %w", err)
	}

	if rowsAffected == 0 {
		logrus.WithField("subscription_id", id).Warn("Подписка не найдена для удаления")
		return fmt.Errorf("подписка с id %s не найдена", id)
	}

	logrus.WithField("subscription_id", id).Info("Подписка успешно удалена")
	return nil
}

// List получает список подписок с фильтрацией и пагинацией
func (r *SubscriptionRepo) List(ctx context.Context, query models.ListSubscriptionsQuery) ([]models.Subscription, int, error) {
	logrus.WithFields(logrus.Fields{
		"user_id":      query.UserID,
		"service_name": query.ServiceName,
		"limit":        query.Limit,
		"offset":       query.Offset,
	}).Debug("Получение списка подписок")

	baseQuery := `FROM subscriptions WHERE 1=1`
	args := []interface{}{}
	argID := 1

	if query.UserID != nil {
		baseQuery += fmt.Sprintf(" AND user_id = $%d", argID)
		args = append(args, *query.UserID)
		argID++
	}
	if query.ServiceName != nil {
		baseQuery += fmt.Sprintf(" AND service_name ILIKE $%d", argID)
		args = append(args, "%"+*query.ServiceName+"%")
		argID++
	}

	countQuery := "SELECT COUNT(*) " + baseQuery
	var total int
	err := r.db.QueryRowContext(ctx, countQuery, args...).Scan(&total)
	if err != nil {
		logrus.WithError(err).Error("Ошибка подсчета количества подписок")
		return nil, 0, fmt.Errorf("ошибка подсчета записей: %w", err)
	}

	dataQuery := fmt.Sprintf(
		`SELECT id, service_name, price, user_id, start_date, end_date, created_at, updated_at 
         %s 
         ORDER BY created_at DESC 
         LIMIT $%d OFFSET $%d`,
		baseQuery,
		argID,
		argID+1,
	)

	args = append(args, query.Limit, query.Offset)

	rows, err := r.db.QueryContext(ctx, dataQuery, args...)
	if err != nil {
		logrus.WithError(err).Error("Ошибка получения списка подписок")
		return nil, 0, fmt.Errorf("ошибка получения подписок: %w", err)
	}
	defer rows.Close()

	subscriptions := []models.Subscription{}
	for rows.Next() {
		var dbModel models.SubscriptionDB
		err := rows.Scan(
			&dbModel.ID,
			&dbModel.ServiceName,
			&dbModel.Price,
			&dbModel.UserID,
			&dbModel.StartDate,
			&dbModel.EndDate,
			&dbModel.CreatedAt,
			&dbModel.UpdatedAt,
		)
		if err != nil {
			logrus.WithError(err).Error("Ошибка сканирования подписки")
			return nil, 0, fmt.Errorf("ошибка сканирования подписки: %w", err)
		}
		subscriptions = append(subscriptions, *models.FromSubscriptionDB(&dbModel))
	}

	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("ошибка итерации по результатам: %w", err)
	}

	logrus.WithFields(logrus.Fields{
		"count": len(subscriptions),
		"total": total,
	}).Debug("Список подписок успешно получен")

	return subscriptions, total, nil
}

// CalculateCost вычисляет суммарную стоимость подписок за период с фильтрами
func (r *SubscriptionRepo) CalculateCost(ctx context.Context, query models.CalculateCostQuery) (int, int, error) {
	logrus.WithFields(logrus.Fields{
		"user_id":      query.UserID,
		"service_name": query.ServiceName,
		"start_period": query.StartPeriod,
		"end_period":   query.EndPeriod,
	}).Debug("Вычисление стоимости подписок")

	baseQuery := `
        FROM subscriptions 
        WHERE start_date <= $1 
        AND (end_date IS NULL OR end_date >= $2)
    `
	args := []interface{}{query.EndPeriod, query.StartPeriod}
	argID := 3

	if query.UserID != nil {
		baseQuery += fmt.Sprintf(" AND user_id = $%d", argID)
		args = append(args, *query.UserID)
		argID++
	}
	if query.ServiceName != nil {
		baseQuery += fmt.Sprintf(" AND service_name ILIKE $%d", argID)
		args = append(args, "%"+*query.ServiceName+"%")
		argID++
	}

	calcQuery := fmt.Sprintf(`
        SELECT COALESCE(SUM(price), 0) as total_cost, COUNT(*) as count 
        %s
    `, baseQuery)

	var totalCost, count int
	err := r.db.QueryRowContext(ctx, calcQuery, args...).Scan(&totalCost, &count)
	if err != nil {
		logrus.WithError(err).Error("Ошибка вычисления стоимости подписок")
		return 0, 0, fmt.Errorf("ошибка вычисления стоимости: %w", err)
	}

	logrus.WithFields(logrus.Fields{
		"total_cost": totalCost,
		"count":      count,
	}).Debug("Стоимость подписок успешно вычислена")

	return totalCost, count, nil
}

// GetAll получает все подписки из БД (используется для прогрева кеша)
func (r *SubscriptionRepo) GetAll(ctx context.Context) ([]models.Subscription, error) {
	logrus.Debug("Получение всех подписок из БД для кеша")

	query := `
        SELECT id, service_name, price, user_id, start_date, end_date, created_at, updated_at
        FROM subscriptions
        ORDER BY created_at DESC
    `

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		logrus.WithError(err).Error("Ошибка получения всех подписок")
		return nil, fmt.Errorf("ошибка получения всех подписок: %w", err)
	}
	defer rows.Close()

	subscriptions := []models.Subscription{}
	for rows.Next() {
		var dbModel models.SubscriptionDB
		err := rows.Scan(
			&dbModel.ID,
			&dbModel.ServiceName,
			&dbModel.Price,
			&dbModel.UserID,
			&dbModel.StartDate,
			&dbModel.EndDate,
			&dbModel.CreatedAt,
			&dbModel.UpdatedAt,
		)
		if err != nil {
			logrus.WithError(err).Error("Ошибка сканирования подписки")
			return nil, fmt.Errorf("ошибка сканирования подписки: %w", err)
		}
		subscriptions = append(subscriptions, *models.FromSubscriptionDB(&dbModel))
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("ошибка итерации по результатам: %w", err)
	}

	logrus.WithField("count", len(subscriptions)).Info("Все подписки успешно загружены для кеша")
	return subscriptions, nil
}

package http

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/112Alex/subscription-service/internal/models"
	"github.com/112Alex/subscription-service/internal/service"
	"github.com/google/uuid"
	"github.com/gorilla/mux"
	"github.com/sirupsen/logrus"
)

// Handler содержит все HTTP обработчики для работы с подписками
type Handler struct {
	service service.SubscriptionService
}

// NewHandler создает новый экземпляр HTTP handler
func NewHandler(service service.SubscriptionService) *Handler {
	return &Handler{
		service: service,
	}
}

// CreateSubscription godoc
// @Summary Создать новую подписку
// @Description Создает новую подписку пользователя
// @Tags subscriptions
// @Accept json
// @Produce json
// @Param subscription body models.CreateSubscriptionRequest true "Данные подписки"
// @Success 201 {object} models.Subscription
// @Failure 400 {object} models.ErrorResponse
// @Failure 500 {object} models.ErrorResponse
// @Router /api/v1/subscriptions [post]
func (h *Handler) CreateSubscription(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	var req models.CreateSubscriptionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		logrus.WithError(err).Warn("Ошибка декодирования JSON запроса")
		respondWithError(w, http.StatusBadRequest, "invalid_request", "Некорректный формат JSON")
		return
	}

	subscription, err := h.service.Create(ctx, &req)
	if err != nil {
		logrus.WithError(err).Error("Ошибка создания подписки")
		respondWithError(w, http.StatusBadRequest, "creation_failed", err.Error())
		return
	}

	respondWithJSON(w, http.StatusCreated, subscription)
}

// GetSubscription godoc
// @Summary Получить подписку по ID
// @Description Возвращает подписку по её уникальному идентификатору
// @Tags subscriptions
// @Produce json
// @Param id path string true "ID подписки (UUID)"
// @Success 200 {object} models.Subscription
// @Failure 400 {object} models.ErrorResponse
// @Failure 404 {object} models.ErrorResponse
// @Failure 500 {object} models.ErrorResponse
// @Router /api/v1/subscriptions/{id} [get]
func (h *Handler) GetSubscription(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	vars := mux.Vars(r)
	idStr := vars["id"]

	id, err := uuid.Parse(idStr)
	if err != nil {
		logrus.WithError(err).Warn("Некорректный формат UUID")
		respondWithError(w, http.StatusBadRequest, "invalid_id", "Некорректный формат ID")
		return
	}

	subscription, err := h.service.GetByID(ctx, id)
	if err != nil {
		logrus.WithError(err).Warn("Подписка не найдена")
		respondWithError(w, http.StatusNotFound, "not_found", "Подписка не найдена")
		return
	}

	respondWithJSON(w, http.StatusOK, subscription)
}

// UpdateSubscription godoc
// @Summary Обновить подписку
// @Description Обновляет существующую подписку
// @Tags subscriptions
// @Accept json
// @Produce json
// @Param id path string true "ID подписки (UUID)"
// @Param subscription body models.UpdateSubscriptionRequest true "Данные для обновления"
// @Success 200 {object} models.Subscription
// @Failure 400 {object} models.ErrorResponse
// @Failure 404 {object} models.ErrorResponse
// @Failure 500 {object} models.ErrorResponse
// @Router /api/v1/subscriptions/{id} [put]
func (h *Handler) UpdateSubscription(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	vars := mux.Vars(r)
	idStr := vars["id"]

	id, err := uuid.Parse(idStr)
	if err != nil {
		logrus.WithError(err).Warn("Некорректный формат UUID")
		respondWithError(w, http.StatusBadRequest, "invalid_id", "Некорректный формат ID")
		return
	}

	var req models.UpdateSubscriptionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		logrus.WithError(err).Warn("Ошибка декодирования JSON запроса")
		respondWithError(w, http.StatusBadRequest, "invalid_request", "Некорректный формат JSON")
		return
	}

	subscription, err := h.service.Update(ctx, id, &req)
	if err != nil {
		logrus.WithError(err).Error("Ошибка обновления подписки")
		respondWithError(w, http.StatusBadRequest, "update_failed", err.Error())
		return
	}

	respondWithJSON(w, http.StatusOK, subscription)
}

// DeleteSubscription godoc
// @Summary Удалить подписку
// @Description Удаляет подписку по ID
// @Tags subscriptions
// @Produce json
// @Param id path string true "ID подписки (UUID)"
// @Success 200 {object} models.SuccessResponse
// @Failure 400 {object} models.ErrorResponse
// @Failure 404 {object} models.ErrorResponse
// @Failure 500 {object} models.ErrorResponse
// @Router /api/v1/subscriptions/{id} [delete]
func (h *Handler) DeleteSubscription(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	vars := mux.Vars(r)
	idStr := vars["id"]

	id, err := uuid.Parse(idStr)
	if err != nil {
		logrus.WithError(err).Warn("Некорректный формат UUID")
		respondWithError(w, http.StatusBadRequest, "invalid_id", "Некорректный формат ID")
		return
	}

	if err := h.service.Delete(ctx, id); err != nil {
		logrus.WithError(err).Error("Ошибка удаления подписки")
		respondWithError(w, http.StatusNotFound, "delete_failed", err.Error())
		return
	}

	respondWithJSON(w, http.StatusOK, models.SuccessResponse{
		Message: "Подписка успешно удалена",
	})
}

// ListSubscriptions godoc
// @Summary Получить список подписок
// @Description Возвращает список подписок с фильтрацией и пагинацией
// @Tags subscriptions
// @Produce json
// @Param user_id query string false "UUID пользователя"
// @Param service_name query string false "Название сервиса"
// @Param limit query int false "Количество записей на странице (по умолчанию 50, макс 100)"
// @Param offset query int false "Смещение для пагинации (по умолчанию 0)"
// @Success 200 {object} models.ListResponse
// @Failure 400 {object} models.ErrorResponse
// @Failure 500 {object} models.ErrorResponse
// @Router /api/v1/subscriptions [get]
func (h *Handler) ListSubscriptions(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	query := models.ListSubscriptionsQuery{
		Limit:  50,
		Offset: 0,
	}

	// Парсим query параметры
	if userIDStr := r.URL.Query().Get("user_id"); userIDStr != "" {
		userID, err := uuid.Parse(userIDStr)
		if err != nil {
			respondWithError(w, http.StatusBadRequest, "invalid_user_id", "Некорректный формат user_id")
			return
		}
		query.UserID = &userID
	}

	if serviceName := r.URL.Query().Get("service_name"); serviceName != "" {
		query.ServiceName = &serviceName
	}

	if limitStr := r.URL.Query().Get("limit"); limitStr != "" {
		limit, err := strconv.Atoi(limitStr)
		if err != nil || limit < 1 {
			respondWithError(w, http.StatusBadRequest, "invalid_limit", "Limit должен быть положительным числом")
			return
		}
		query.Limit = limit
	}

	if offsetStr := r.URL.Query().Get("offset"); offsetStr != "" {
		offset, err := strconv.Atoi(offsetStr)
		if err != nil || offset < 0 {
			respondWithError(w, http.StatusBadRequest, "invalid_offset", "Offset должен быть неотрицательным числом")
			return
		}
		query.Offset = offset
	}

	response, err := h.service.List(ctx, query)
	if err != nil {
		logrus.WithError(err).Error("Ошибка получения списка подписок")
		respondWithError(w, http.StatusInternalServerError, "list_failed", err.Error())
		return
	}

	respondWithJSON(w, http.StatusOK, response)
}

// CalculateCost godoc
// @Summary Вычислить стоимость подписок
// @Description Вычисляет суммарную стоимость подписок за период с фильтрацией
// @Tags subscriptions
// @Produce json
// @Param user_id query string false "UUID пользователя"
// @Param service_name query string false "Название сервиса"
// @Param start_period query string true "Начало периода (MM-YYYY)"
// @Param end_period query string true "Конец периода (MM-YYYY)"
// @Success 200 {object} models.CostCalculationResponse
// @Failure 400 {object} models.ErrorResponse
// @Failure 500 {object} models.ErrorResponse
// @Router /api/v1/subscriptions/cost [get]
func (h *Handler) CalculateCost(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	query := models.CalculateCostQuery{}

	// Парсим обязательные параметры
	startPeriod := r.URL.Query().Get("start_period")
	if startPeriod == "" {
		respondWithError(w, http.StatusBadRequest, "missing_start_period", "Параметр start_period обязателен")
		return
	}
	query.StartPeriod = startPeriod

	endPeriod := r.URL.Query().Get("end_period")
	if endPeriod == "" {
		respondWithError(w, http.StatusBadRequest, "missing_end_period", "Параметр end_period обязателен")
		return
	}
	query.EndPeriod = endPeriod

	// Парсим опциональные параметры
	if userIDStr := r.URL.Query().Get("user_id"); userIDStr != "" {
		userID, err := uuid.Parse(userIDStr)
		if err != nil {
			respondWithError(w, http.StatusBadRequest, "invalid_user_id", "Некорректный формат user_id")
			return
		}
		query.UserID = &userID
	}

	if serviceName := r.URL.Query().Get("service_name"); serviceName != "" {
		query.ServiceName = &serviceName
	}

	response, err := h.service.CalculateCost(ctx, query)
	if err != nil {
		logrus.WithError(err).Error("Ошибка вычисления стоимости")
		respondWithError(w, http.StatusBadRequest, "calculation_failed", err.Error())
		return
	}

	respondWithJSON(w, http.StatusOK, response)
}

// HealthCheck godoc
// @Summary Проверка здоровья сервиса
// @Description Возвращает статус работоспособности сервиса
// @Tags health
// @Produce json
// @Success 200 {object} map[string]interface{}
// @Router /api/v1/health [get]
func (h *Handler) HealthCheck(w http.ResponseWriter, r *http.Request) {
	// Здесь можно добавить проверки БД, Kafka, кеша
	health := map[string]interface{}{
		"status":    "healthy",
		"timestamp": time.Now().UTC(),
		"service":   "subscription-service",
	}

	respondWithJSON(w, http.StatusOK, health)
}

// GetCacheStats godoc
// @Summary Статистика кеша
// @Description Возвращает статистику использования кеша
// @Tags monitoring
// @Produce json
// @Success 200 {object} map[string]interface{}
// @Router /api/v1/cache/stats [get]
func (h *Handler) GetCacheStats(w http.ResponseWriter, r *http.Request) {
	stats := h.service.GetCacheStats()
	respondWithJSON(w, http.StatusOK, stats)
}

// respondWithJSON отправляет JSON ответ с указанным статус кодом
func respondWithJSON(w http.ResponseWriter, statusCode int, data interface{}) {
	w.WriteHeader(statusCode)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		logrus.WithError(err).Error("Ошибка кодирования JSON ответа")
	}
}

// respondWithError отправляет JSON ответ с ошибкой
func respondWithError(w http.ResponseWriter, statusCode int, errorCode, message string) {
	response := models.ErrorResponse{
		Error:   errorCode,
		Message: message,
		Code:    statusCode,
	}
	respondWithJSON(w, statusCode, response)
}

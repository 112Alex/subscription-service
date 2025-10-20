package http

import (
	"net/http"

	"github.com/112Alex/subscription-service/internal/service"
	"github.com/gorilla/mux"
	httpSwagger "github.com/swaggo/http-swagger"
)

// SetupRouter настраивает все маршруты приложения
func SetupRouter(service service.SubscriptionService) *mux.Router {
	handler := NewHandler(service)
	router := mux.NewRouter()

	// Применяем глобальные middleware
	router.Use(RecoveryMiddleware)
	router.Use(LoggingMiddleware)
	router.Use(CORSMiddleware)
	router.Use(ContentTypeMiddleware)

	// API v1 routes
	apiV1 := router.PathPrefix("/api/v1").Subrouter()

	// Subscription endpoints
	apiV1.HandleFunc("/subscriptions", handler.CreateSubscription).Methods(http.MethodPost, http.MethodOptions)
	apiV1.HandleFunc("/subscriptions", handler.ListSubscriptions).Methods(http.MethodGet, http.MethodOptions)
	apiV1.HandleFunc("/subscriptions/{id}", handler.GetSubscription).Methods(http.MethodGet, http.MethodOptions)
	apiV1.HandleFunc("/subscriptions/{id}", handler.UpdateSubscription).Methods(http.MethodPut, http.MethodOptions)
	apiV1.HandleFunc("/subscriptions/{id}", handler.DeleteSubscription).Methods(http.MethodDelete, http.MethodOptions)

	// Cost calculation endpoint
	apiV1.HandleFunc("/subscriptions/cost", handler.CalculateCost).Methods(http.MethodGet, http.MethodOptions)

	// Health and monitoring endpoints
	apiV1.HandleFunc("/health", handler.HealthCheck).Methods(http.MethodGet)
	apiV1.HandleFunc("/cache/stats", handler.GetCacheStats).Methods(http.MethodGet)

	// Swagger documentation
	router.PathPrefix("/swagger/").Handler(httpSwagger.WrapHandler)

	return router
}

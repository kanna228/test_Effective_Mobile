package http

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"time"

	"github.com/dias/test-effective-mobile/internal/domain"
	"github.com/dias/test-effective-mobile/internal/service"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type subscriptionService interface {
	Create(ctx context.Context, input domain.CreateSubscription) (domain.Subscription, error)
	Get(ctx context.Context, id uuid.UUID) (domain.Subscription, error)
	List(ctx context.Context, filter domain.SubscriptionFilter) ([]domain.Subscription, error)
	Update(ctx context.Context, id uuid.UUID, input domain.UpdateSubscription) (domain.Subscription, error)
	Delete(ctx context.Context, id uuid.UUID) error
	Sum(ctx context.Context, filter domain.SumFilter) (int, error)
}

type Handler struct {
	service subscriptionService
	logger  *zap.Logger
}

func NewRouter(subscriptionService subscriptionService, logger *zap.Logger) http.Handler {
	handler := &Handler{
		service: subscriptionService,
		logger:  logger,
	}

	router := chi.NewRouter()
	router.Use(middleware.RequestID)
	router.Use(middleware.RealIP)
	router.Use(middleware.Recoverer)
	router.Use(handler.logRequest)
	router.Use(cors.Handler(cors.Options{
		AllowedOrigins: []string{"*"},
		AllowedMethods: []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders: []string{"Accept", "Authorization", "Content-Type", "X-CSRF-Token"},
	}))

	router.Get("/health", handler.health)
	router.Get("/healthz", handler.health)

	router.Route("/api/v1", func(router chi.Router) {
		router.Post("/subscriptions", handler.createSubscription)
		router.Get("/subscriptions", handler.listSubscriptions)
		router.Get("/subscriptions/sum", handler.sumSubscriptions)
		router.Get("/subscriptions/{id}", handler.getSubscription)
		router.Put("/subscriptions/{id}", handler.updateSubscription)
		router.Delete("/subscriptions/{id}", handler.deleteSubscription)
	})

	return router
}

func (h *Handler) health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *Handler) createSubscription(w http.ResponseWriter, r *http.Request) {
	var input domain.CreateSubscription
	if err := decodeJSON(r, &input); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	item, err := h.service.Create(r.Context(), input)
	if err != nil {
		h.handleError(w, err)
		return
	}

	writeJSON(w, http.StatusCreated, item)
}

func (h *Handler) getSubscription(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(w, r)
	if !ok {
		return
	}

	item, err := h.service.Get(r.Context(), id)
	if err != nil {
		h.handleError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, item)
}

func (h *Handler) listSubscriptions(w http.ResponseWriter, r *http.Request) {
	filter, ok := parseListFilter(w, r)
	if !ok {
		return
	}

	items, err := h.service.List(r.Context(), filter)
	if err != nil {
		h.handleError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (h *Handler) updateSubscription(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(w, r)
	if !ok {
		return
	}

	var input domain.UpdateSubscription
	if err := decodeJSON(r, &input); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	item, err := h.service.Update(r.Context(), id, input)
	if err != nil {
		h.handleError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, item)
}

func (h *Handler) deleteSubscription(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(w, r)
	if !ok {
		return
	}

	if err := h.service.Delete(r.Context(), id); err != nil {
		h.handleError(w, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) sumSubscriptions(w http.ResponseWriter, r *http.Request) {
	filter, ok := parseSumFilter(w, r)
	if !ok {
		return
	}

	total, err := h.service.Sum(r.Context(), filter)
	if err != nil {
		h.handleError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, map[string]int{"total": total})
}

func (h *Handler) handleError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, service.ErrNotFound):
		writeError(w, http.StatusNotFound, err.Error())
	case errors.Is(err, service.ErrValidation):
		writeError(w, http.StatusBadRequest, err.Error())
	default:
		h.logger.Error("request failed", zap.Error(err))
		writeError(w, http.StatusInternalServerError, "internal server error")
	}
}

func (h *Handler) logRequest(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		startedAt := time.Now()
		ww := middleware.NewWrapResponseWriter(w, r.ProtoMajor)

		next.ServeHTTP(ww, r)

		h.logger.Info("http request",
			zap.String("method", r.Method),
			zap.String("path", r.URL.Path),
			zap.Int("status", ww.Status()),
			zap.Duration("duration", time.Since(startedAt)),
			zap.String("request_id", middleware.GetReqID(r.Context())),
		)
	})
}

func parseID(w http.ResponseWriter, r *http.Request) (uuid.UUID, bool) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid subscription id")
		return uuid.Nil, false
	}

	return id, true
}

func parseListFilter(w http.ResponseWriter, r *http.Request) (domain.SubscriptionFilter, bool) {
	query := r.URL.Query()

	filter := domain.SubscriptionFilter{
		Limit:  parseInt(query.Get("limit"), 50),
		Offset: parseInt(query.Get("offset"), 0),
	}

	if value := query.Get("user_id"); value != "" {
		userID, err := uuid.Parse(value)
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid user_id")
			return domain.SubscriptionFilter{}, false
		}
		filter.UserID = &userID
	}

	if value := query.Get("service_name"); value != "" {
		filter.ServiceName = &value
	}

	return filter, true
}

func parseSumFilter(w http.ResponseWriter, r *http.Request) (domain.SumFilter, bool) {
	query := r.URL.Query()

	fromValue := query.Get("period_from")
	toValue := query.Get("period_to")
	if fromValue == "" || toValue == "" {
		writeError(w, http.StatusBadRequest, "period_from and period_to are required")
		return domain.SumFilter{}, false
	}

	from, err := domain.ParseMonthDate(fromValue)
	if err != nil {
		writeError(w, http.StatusBadRequest, "period_from must be in MM-YYYY format")
		return domain.SumFilter{}, false
	}

	to, err := domain.ParseMonthDate(toValue)
	if err != nil {
		writeError(w, http.StatusBadRequest, "period_to must be in MM-YYYY format")
		return domain.SumFilter{}, false
	}

	filter := domain.SumFilter{
		From: from,
		To:   to,
	}

	if value := query.Get("user_id"); value != "" {
		userID, err := uuid.Parse(value)
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid user_id")
			return domain.SumFilter{}, false
		}
		filter.UserID = &userID
	}

	if value := query.Get("service_name"); value != "" {
		filter.ServiceName = &value
	}

	return filter, true
}

func decodeJSON(r *http.Request, dest any) error {
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(dest); err != nil {
		if errors.Is(err, io.EOF) {
			return fmt.Errorf("request body is required")
		}

		return err
	}

	return nil
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

func parseInt(value string, fallback int) int {
	if value == "" {
		return fallback
	}

	parsed, err := strconv.Atoi(value)
	if err != nil {
		return fallback
	}

	return parsed
}

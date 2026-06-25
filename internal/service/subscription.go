package service

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/dias/test-effective-mobile/internal/domain"
	"github.com/google/uuid"
)

var (
	ErrNotFound   = errors.New("subscription not found")
	ErrValidation = errors.New("validation error")
)

type SubscriptionRepository interface {
	Create(ctx context.Context, input domain.CreateSubscription) (domain.Subscription, error)
	Get(ctx context.Context, id uuid.UUID) (domain.Subscription, error)
	List(ctx context.Context, filter domain.SubscriptionFilter) ([]domain.Subscription, error)
	Update(ctx context.Context, id uuid.UUID, input domain.UpdateSubscription) (domain.Subscription, error)
	Delete(ctx context.Context, id uuid.UUID) error
	Sum(ctx context.Context, filter domain.SumFilter) (int, error)
}

type SubscriptionService struct {
	repo SubscriptionRepository
}

func NewSubscriptionService(repo SubscriptionRepository) *SubscriptionService {
	return &SubscriptionService{repo: repo}
}

func (s *SubscriptionService) Create(ctx context.Context, input domain.CreateSubscription) (domain.Subscription, error) {
	if err := validateSubscription(input.ServiceName, input.Price, input.UserID, input.StartDate, input.EndDate); err != nil {
		return domain.Subscription{}, err
	}

	return s.repo.Create(ctx, input)
}

func (s *SubscriptionService) Get(ctx context.Context, id uuid.UUID) (domain.Subscription, error) {
	return s.repo.Get(ctx, id)
}

func (s *SubscriptionService) List(ctx context.Context, filter domain.SubscriptionFilter) ([]domain.Subscription, error) {
	if filter.Limit <= 0 || filter.Limit > 100 {
		filter.Limit = 50
	}
	if filter.Offset < 0 {
		filter.Offset = 0
	}

	return s.repo.List(ctx, filter)
}

func (s *SubscriptionService) Update(ctx context.Context, id uuid.UUID, input domain.UpdateSubscription) (domain.Subscription, error) {
	if err := validateSubscription(input.ServiceName, input.Price, input.UserID, input.StartDate, input.EndDate); err != nil {
		return domain.Subscription{}, err
	}

	return s.repo.Update(ctx, id, input)
}

func (s *SubscriptionService) Delete(ctx context.Context, id uuid.UUID) error {
	return s.repo.Delete(ctx, id)
}

func (s *SubscriptionService) Sum(ctx context.Context, filter domain.SumFilter) (int, error) {
	if filter.From.After(filter.To.Time) {
		return 0, fmt.Errorf("%w: period_from must be before or equal period_to", ErrValidation)
	}

	return s.repo.Sum(ctx, filter)
}

func validateSubscription(serviceName string, price int, userID uuid.UUID, startDate domain.MonthDate, endDate *domain.MonthDate) error {
	if strings.TrimSpace(serviceName) == "" {
		return fmt.Errorf("%w: service_name is required", ErrValidation)
	}
	if price <= 0 {
		return fmt.Errorf("%w: price must be greater than zero", ErrValidation)
	}
	if userID == uuid.Nil {
		return fmt.Errorf("%w: user_id is required", ErrValidation)
	}
	if startDate.IsZero() {
		return fmt.Errorf("%w: start_date is required", ErrValidation)
	}
	if endDate != nil && endDate.Before(startDate.Time) {
		return fmt.Errorf("%w: end_date must be after or equal start_date", ErrValidation)
	}

	return nil
}

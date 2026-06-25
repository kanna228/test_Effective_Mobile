package service

import (
	"context"
	"errors"
	"testing"

	"github.com/dias/test-effective-mobile/internal/domain"
	"github.com/google/uuid"
)

func TestCreateValidatesInput(t *testing.T) {
	t.Parallel()

	svc := NewSubscriptionService(noopRepository{})
	startDate, _ := domain.ParseMonthDate("07-2025")

	_, err := svc.Create(context.Background(), domain.CreateSubscription{
		ServiceName: "Yandex Plus",
		Price:       400,
		UserID:      uuid.Nil,
		StartDate:   startDate,
	})
	if !errors.Is(err, ErrValidation) {
		t.Fatalf("expected validation error, got %v", err)
	}
}

func TestSumRejectsInvalidPeriod(t *testing.T) {
	t.Parallel()

	svc := NewSubscriptionService(noopRepository{})
	from, _ := domain.ParseMonthDate("12-2025")
	to, _ := domain.ParseMonthDate("07-2025")

	_, err := svc.Sum(context.Background(), domain.SumFilter{From: from, To: to})
	if !errors.Is(err, ErrValidation) {
		t.Fatalf("expected validation error, got %v", err)
	}
}

func TestListNormalizesPagination(t *testing.T) {
	t.Parallel()

	repo := &capturingRepository{}
	svc := NewSubscriptionService(repo)

	_, err := svc.List(context.Background(), domain.SubscriptionFilter{Limit: 1000, Offset: -10})
	if err != nil {
		t.Fatalf("list subscriptions: %v", err)
	}
	if repo.filter.Limit != 50 {
		t.Fatalf("expected default limit 50, got %d", repo.filter.Limit)
	}
	if repo.filter.Offset != 0 {
		t.Fatalf("expected default offset 0, got %d", repo.filter.Offset)
	}
}

type noopRepository struct{}

func (noopRepository) Create(context.Context, domain.CreateSubscription) (domain.Subscription, error) {
	return domain.Subscription{}, nil
}

func (noopRepository) Get(context.Context, uuid.UUID) (domain.Subscription, error) {
	return domain.Subscription{}, nil
}

func (noopRepository) List(context.Context, domain.SubscriptionFilter) ([]domain.Subscription, error) {
	return nil, nil
}

func (noopRepository) Update(context.Context, uuid.UUID, domain.UpdateSubscription) (domain.Subscription, error) {
	return domain.Subscription{}, nil
}

func (noopRepository) Delete(context.Context, uuid.UUID) error {
	return nil
}

func (noopRepository) Sum(context.Context, domain.SumFilter) (int, error) {
	return 0, nil
}

type capturingRepository struct {
	noopRepository
	filter domain.SubscriptionFilter
}

func (r *capturingRepository) List(_ context.Context, filter domain.SubscriptionFilter) ([]domain.Subscription, error) {
	r.filter = filter
	return nil, nil
}

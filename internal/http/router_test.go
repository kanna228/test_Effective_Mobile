package http

import (
	"bytes"
	"context"
	stdhttp "net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/dias/test-effective-mobile/internal/domain"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

func TestCreateSubscriptionRoute(t *testing.T) {
	t.Parallel()

	service := &stubSubscriptionService{}
	router := NewRouter(service, zap.NewNop())

	body := []byte(`{
		"service_name": "Yandex Plus",
		"price": 400,
		"user_id": "60601fee-2bf1-4721-ae6f-7636e79a0cba",
		"start_date": "07-2025"
	}`)
	request := httptest.NewRequest(stdhttp.MethodPost, "/api/v1/subscriptions", bytes.NewReader(body))
	request.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()

	router.ServeHTTP(response, request)

	if response.Code != stdhttp.StatusCreated {
		t.Fatalf("expected status 201, got %d: %s", response.Code, response.Body.String())
	}
	if service.created.ServiceName != "Yandex Plus" {
		t.Fatalf("unexpected service name: %s", service.created.ServiceName)
	}
}

func TestSumSubscriptionRouteRequiresPeriod(t *testing.T) {
	t.Parallel()

	router := NewRouter(&stubSubscriptionService{}, zap.NewNop())
	request := httptest.NewRequest(stdhttp.MethodGet, "/api/v1/subscriptions/sum", nil)
	response := httptest.NewRecorder()

	router.ServeHTTP(response, request)

	if response.Code != stdhttp.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", response.Code)
	}
}

type stubSubscriptionService struct {
	created domain.CreateSubscription
}

func (s *stubSubscriptionService) Create(_ context.Context, input domain.CreateSubscription) (domain.Subscription, error) {
	s.created = input
	return domain.Subscription{
		ID:          uuid.MustParse("11111111-1111-1111-1111-111111111111"),
		ServiceName: input.ServiceName,
		Price:       input.Price,
		UserID:      input.UserID,
		StartDate:   input.StartDate,
		EndDate:     input.EndDate,
		CreatedAt:   time.Date(2025, 7, 1, 0, 0, 0, 0, time.UTC),
		UpdatedAt:   time.Date(2025, 7, 1, 0, 0, 0, 0, time.UTC),
	}, nil
}

func (s *stubSubscriptionService) Get(context.Context, uuid.UUID) (domain.Subscription, error) {
	return domain.Subscription{}, nil
}

func (s *stubSubscriptionService) List(context.Context, domain.SubscriptionFilter) ([]domain.Subscription, error) {
	return nil, nil
}

func (s *stubSubscriptionService) Update(context.Context, uuid.UUID, domain.UpdateSubscription) (domain.Subscription, error) {
	return domain.Subscription{}, nil
}

func (s *stubSubscriptionService) Delete(context.Context, uuid.UUID) error {
	return nil
}

func (s *stubSubscriptionService) Sum(context.Context, domain.SumFilter) (int, error) {
	return 0, nil
}

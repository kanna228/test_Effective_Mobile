package postgres

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/dias/test-effective-mobile/internal/domain"
	"github.com/dias/test-effective-mobile/internal/service"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type SubscriptionRepository struct {
	db *pgxpool.Pool
}

func NewSubscriptionRepository(db *pgxpool.Pool) *SubscriptionRepository {
	return &SubscriptionRepository{db: db}
}

func (r *SubscriptionRepository) Create(ctx context.Context, input domain.CreateSubscription) (domain.Subscription, error) {
	const query = `
		INSERT INTO subscriptions (service_name, price, user_id, start_date, end_date)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, service_name, price, user_id, start_date, end_date, created_at, updated_at`

	return scanSubscription(r.db.QueryRow(ctx, query,
		input.ServiceName,
		input.Price,
		input.UserID,
		input.StartDate.Time,
		nullableMonthDate(input.EndDate),
	))
}

func (r *SubscriptionRepository) Get(ctx context.Context, id uuid.UUID) (domain.Subscription, error) {
	const query = `
		SELECT id, service_name, price, user_id, start_date, end_date, created_at, updated_at
		FROM subscriptions
		WHERE id = $1`

	return scanSubscription(r.db.QueryRow(ctx, query, id))
}

func (r *SubscriptionRepository) List(ctx context.Context, filter domain.SubscriptionFilter) ([]domain.Subscription, error) {
	query := `
		SELECT id, service_name, price, user_id, start_date, end_date, created_at, updated_at
		FROM subscriptions`

	args := make([]any, 0, 4)
	conditions := make([]string, 0, 2)

	if filter.UserID != nil {
		args = append(args, *filter.UserID)
		conditions = append(conditions, fmt.Sprintf("user_id = $%d", len(args)))
	}
	if filter.ServiceName != nil {
		args = append(args, *filter.ServiceName)
		conditions = append(conditions, fmt.Sprintf("service_name ILIKE $%d", len(args)))
	}

	if len(conditions) > 0 {
		query += " WHERE " + strings.Join(conditions, " AND ")
	}

	args = append(args, filter.Limit, filter.Offset)
	query += fmt.Sprintf(" ORDER BY created_at DESC LIMIT $%d OFFSET $%d", len(args)-1, len(args))

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	subscriptions := make([]domain.Subscription, 0)
	for rows.Next() {
		item, err := scanSubscription(rows)
		if err != nil {
			return nil, err
		}
		subscriptions = append(subscriptions, item)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return subscriptions, nil
}

func (r *SubscriptionRepository) Update(ctx context.Context, id uuid.UUID, input domain.UpdateSubscription) (domain.Subscription, error) {
	const query = `
		UPDATE subscriptions
		SET service_name = $2,
			price = $3,
			user_id = $4,
			start_date = $5,
			end_date = $6,
			updated_at = now()
		WHERE id = $1
		RETURNING id, service_name, price, user_id, start_date, end_date, created_at, updated_at`

	return scanSubscription(r.db.QueryRow(ctx, query,
		id,
		input.ServiceName,
		input.Price,
		input.UserID,
		input.StartDate.Time,
		nullableMonthDate(input.EndDate),
	))
}

func (r *SubscriptionRepository) Delete(ctx context.Context, id uuid.UUID) error {
	const query = `DELETE FROM subscriptions WHERE id = $1`

	tag, err := r.db.Exec(ctx, query, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return service.ErrNotFound
	}

	return nil
}

func (r *SubscriptionRepository) Sum(ctx context.Context, filter domain.SumFilter) (int, error) {
	query := `
		SELECT COALESCE(SUM(s.price), 0)
		FROM subscriptions s
		JOIN LATERAL generate_series(
			GREATEST(s.start_date, $2::date),
			LEAST(COALESCE(s.end_date, $1::date), $1::date),
			interval '1 month'
		) months(month) ON true
		WHERE s.start_date <= $1
			AND COALESCE(s.end_date, $1::date) >= $2`

	args := []any{filter.To.Time, filter.From.Time}

	if filter.UserID != nil {
		args = append(args, *filter.UserID)
		query += fmt.Sprintf(" AND user_id = $%d", len(args))
	}
	if filter.ServiceName != nil {
		args = append(args, *filter.ServiceName)
		query += fmt.Sprintf(" AND service_name ILIKE $%d", len(args))
	}

	var total int
	if err := r.db.QueryRow(ctx, query, args...).Scan(&total); err != nil {
		return 0, err
	}

	return total, nil
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanSubscription(row rowScanner) (domain.Subscription, error) {
	var item domain.Subscription
	var startDate time.Time
	var endDate *time.Time

	err := row.Scan(
		&item.ID,
		&item.ServiceName,
		&item.Price,
		&item.UserID,
		&startDate,
		&endDate,
		&item.CreatedAt,
		&item.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Subscription{}, service.ErrNotFound
	}
	if err != nil {
		return domain.Subscription{}, err
	}

	item.StartDate = domain.MonthDate{Time: startDate}
	if endDate != nil {
		item.EndDate = &domain.MonthDate{Time: *endDate}
	}

	return item, nil
}

func nullableMonthDate(value *domain.MonthDate) any {
	if value == nil {
		return nil
	}

	return value.Time
}

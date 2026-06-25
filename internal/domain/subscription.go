package domain

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
)

const MonthLayout = "01-2006"

type MonthDate struct {
	time.Time
}

func ParseMonthDate(value string) (MonthDate, error) {
	parsed, err := time.Parse(MonthLayout, value)
	if err != nil {
		return MonthDate{}, fmt.Errorf("date must be in MM-YYYY format")
	}

	return MonthDate{Time: parsed}, nil
}

func (d MonthDate) MarshalJSON() ([]byte, error) {
	return json.Marshal(d.Format(MonthLayout))
}

func (d *MonthDate) UnmarshalJSON(data []byte) error {
	var value string
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}

	parsed, err := ParseMonthDate(value)
	if err != nil {
		return err
	}

	*d = parsed
	return nil
}

type Subscription struct {
	ID          uuid.UUID  `json:"id"`
	ServiceName string     `json:"service_name"`
	Price       int        `json:"price"`
	UserID      uuid.UUID  `json:"user_id"`
	StartDate   MonthDate  `json:"start_date"`
	EndDate     *MonthDate `json:"end_date,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

type CreateSubscription struct {
	ServiceName string     `json:"service_name"`
	Price       int        `json:"price"`
	UserID      uuid.UUID  `json:"user_id"`
	StartDate   MonthDate  `json:"start_date"`
	EndDate     *MonthDate `json:"end_date,omitempty"`
}

type UpdateSubscription struct {
	ServiceName string     `json:"service_name"`
	Price       int        `json:"price"`
	UserID      uuid.UUID  `json:"user_id"`
	StartDate   MonthDate  `json:"start_date"`
	EndDate     *MonthDate `json:"end_date,omitempty"`
}

type SubscriptionFilter struct {
	UserID      *uuid.UUID
	ServiceName *string
	Limit       int
	Offset      int
}

type SumFilter struct {
	From        MonthDate
	To          MonthDate
	UserID      *uuid.UUID
	ServiceName *string
}

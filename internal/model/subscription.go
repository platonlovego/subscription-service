package model

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
)

// MonthYear — кастомный тип для хранения месяца и года в формате MM-YYYY
type MonthYear struct {
	time.Time
}

func NewMonthYear(t time.Time) MonthYear {
	// Всегда храним первое число месяца
	return MonthYear{time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, time.UTC)}
}

func ParseMonthYear(s string) (MonthYear, error) {
	t, err := time.Parse("01-2006", s)
	if err != nil {
		return MonthYear{}, fmt.Errorf("неверный формат даты, ожидается MM-YYYY: %w", err)
	}
	return MonthYear{t}, nil
}

func (m MonthYear) MarshalJSON() ([]byte, error) {
	if m.IsZero() {
		return []byte("null"), nil
	}
	return json.Marshal(m.Format("01-2006"))
}

func (m *MonthYear) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return err
	}
	parsed, err := ParseMonthYear(s)
	if err != nil {
		return err
	}
	*m = parsed
	return nil
}

func (m MonthYear) Value() (driver.Value, error) {
	if m.IsZero() {
		return nil, nil
	}
	return m.Time, nil
}

func (m *MonthYear) Scan(value interface{}) error {
	if value == nil {
		return nil
	}
	t, ok := value.(time.Time)
	if !ok {
		return fmt.Errorf("не удалось привести тип %T к MonthYear", value)
	}
	m.Time = time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, time.UTC)
	return nil
}

// MonthsBetween возвращает количество месяцев между двумя датами включительно
func MonthsBetween(from, to MonthYear) int {
	months := (to.Year()-from.Year())*12 + int(to.Month()) - int(from.Month()) + 1
	if months < 0 {
		return 0
	}
	return months
}

// ---

type Subscription struct {
	ID          uuid.UUID  `db:"id"           json:"id"`
	ServiceName string     `db:"service_name" json:"service_name"`
	Price       int        `db:"price"        json:"price"`
	UserID      uuid.UUID  `db:"user_id"      json:"user_id"`
	StartDate   MonthYear  `db:"start_date"   json:"start_date"`
	EndDate     *MonthYear `db:"end_date"     json:"end_date,omitempty"`
	CreatedAt   time.Time  `db:"created_at"   json:"created_at"`
}

type CreateSubscriptionInput struct {
	ServiceName string     `json:"service_name" binding:"required"`
	Price       int        `json:"price"        binding:"required,min=1"`
	UserID      uuid.UUID  `json:"user_id"      binding:"required"`
	StartDate   MonthYear  `json:"start_date"   binding:"required"`
	EndDate     *MonthYear `json:"end_date"`
}

type UpdateSubscriptionInput struct {
	ServiceName *string    `json:"service_name"`
	Price       *int       `json:"price"        binding:"omitempty,min=1"`
	StartDate   *MonthYear `json:"start_date"`
	EndDate     *MonthYear `json:"end_date"`
}

type TotalCostResponse struct {
	Total    int    `json:"total"`
	Currency string `json:"currency"`
	From     string `json:"from"`
	To       string `json:"to"`
}

type ListFilter struct {
	UserID  *uuid.UUID
	Page    int
	PerPage int
}

type TotalFilter struct {
	UserID      *uuid.UUID
	ServiceName *string
	From        MonthYear
	To          MonthYear
}

package repository

import (
	"database/sql"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	"github.com/sirupsen/logrus"

	"subscription-service/internal/model"
)

var ErrNotFound = errors.New("запись не найдена")

type SubscriptionRepo struct {
	db  *sqlx.DB
	log *logrus.Logger
}

func New(db *sqlx.DB, log *logrus.Logger) *SubscriptionRepo {
	return &SubscriptionRepo{db: db, log: log}
}

func (r *SubscriptionRepo) Create(input model.CreateSubscriptionInput) (*model.Subscription, error) {
	var sub model.Subscription

	query := `
		INSERT INTO subscriptions (service_name, price, user_id, start_date, end_date)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, service_name, price, user_id, start_date, end_date, created_at
	`

	var endDate interface{}
	if input.EndDate != nil {
		endDate = input.EndDate.Time
	}

	err := r.db.QueryRowx(query,
		input.ServiceName,
		input.Price,
		input.UserID,
		input.StartDate.Time,
		endDate,
	).StructScan(&sub)

	if err != nil {
		r.log.WithError(err).Error("ошибка при создании подписки")
		return nil, fmt.Errorf("create subscription: %w", err)
	}

	return &sub, nil
}

func (r *SubscriptionRepo) GetByID(id uuid.UUID) (*model.Subscription, error) {
	var sub model.Subscription

	err := r.db.QueryRowx(
		`SELECT id, service_name, price, user_id, start_date, end_date, created_at
		 FROM subscriptions WHERE id = $1`, id,
	).StructScan(&sub)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		r.log.WithError(err).Errorf("ошибка при получении подписки %s", id)
		return nil, fmt.Errorf("get subscription: %w", err)
	}

	return &sub, nil
}

func (r *SubscriptionRepo) List(filter model.ListFilter) ([]model.Subscription, error) {
	query := `
		SELECT id, service_name, price, user_id, start_date, end_date, created_at
		FROM subscriptions
		WHERE ($1::uuid IS NULL OR user_id = $1)
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3
	`

	var userID interface{}
	if filter.UserID != nil {
		userID = *filter.UserID
	}

	offset := (filter.Page - 1) * filter.PerPage

	rows, err := r.db.Queryx(query, userID, filter.PerPage, offset)
	if err != nil {
		r.log.WithError(err).Error("ошибка при получении списка подписок")
		return nil, fmt.Errorf("list subscriptions: %w", err)
	}
	defer rows.Close()

	var result []model.Subscription
	for rows.Next() {
		var sub model.Subscription
		if err := rows.StructScan(&sub); err != nil {
			return nil, fmt.Errorf("scan subscription: %w", err)
		}
		result = append(result, sub)
	}

	return result, nil
}

func (r *SubscriptionRepo) Update(id uuid.UUID, input model.UpdateSubscriptionInput) (*model.Subscription, error) {
	// Сначала проверяем, что запись существует
	existing, err := r.GetByID(id)
	if err != nil {
		return nil, err
	}

	// Обновляем только переданные поля
	if input.ServiceName != nil {
		existing.ServiceName = *input.ServiceName
	}
	if input.Price != nil {
		existing.Price = *input.Price
	}
	if input.StartDate != nil {
		existing.StartDate = *input.StartDate
	}
	if input.EndDate != nil {
		existing.EndDate = input.EndDate
	}

	var endDate interface{}
	if existing.EndDate != nil {
		endDate = existing.EndDate.Time
	}

	query := `
		UPDATE subscriptions
		SET service_name = $1, price = $2, start_date = $3, end_date = $4
		WHERE id = $5
		RETURNING id, service_name, price, user_id, start_date, end_date, created_at
	`

	var updated model.Subscription
	err = r.db.QueryRowx(query,
		existing.ServiceName,
		existing.Price,
		existing.StartDate.Time,
		endDate,
		id,
	).StructScan(&updated)

	if err != nil {
		r.log.WithError(err).Errorf("ошибка при обновлении подписки %s", id)
		return nil, fmt.Errorf("update subscription: %w", err)
	}

	return &updated, nil
}

func (r *SubscriptionRepo) Delete(id uuid.UUID) error {
	res, err := r.db.Exec(`DELETE FROM subscriptions WHERE id = $1`, id)
	if err != nil {
		r.log.WithError(err).Errorf("ошибка при удалении подписки %s", id)
		return fmt.Errorf("delete subscription: %w", err)
	}

	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}

	return nil
}

// GetForTotal возвращает подписки, которые пересекаются с заданным периодом
func (r *SubscriptionRepo) GetForTotal(filter model.TotalFilter) ([]model.Subscription, error) {
	query := `
		SELECT id, service_name, price, user_id, start_date, end_date, created_at
		FROM subscriptions
		WHERE start_date <= $1
		  AND (end_date IS NULL OR end_date >= $2)
		  AND ($3::uuid IS NULL OR user_id = $3)
		  AND ($4::text IS NULL OR service_name = $4)
	`

	var userID interface{}
	if filter.UserID != nil {
		userID = *filter.UserID
	}

	var serviceName interface{}
	if filter.ServiceName != nil {
		serviceName = *filter.ServiceName
	}

	rows, err := r.db.Queryx(query,
		filter.To.Time,
		filter.From.Time,
		userID,
		serviceName,
	)
	if err != nil {
		r.log.WithError(err).Error("ошибка при получении подписок для подсчёта суммы")
		return nil, fmt.Errorf("get subscriptions for total: %w", err)
	}
	defer rows.Close()

	var result []model.Subscription
	for rows.Next() {
		var sub model.Subscription
		if err := rows.StructScan(&sub); err != nil {
			return nil, fmt.Errorf("scan subscription: %w", err)
		}
		result = append(result, sub)
	}

	return result, nil
}

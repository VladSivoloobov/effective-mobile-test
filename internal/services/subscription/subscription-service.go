// Package subscription for subscription service
package subscription

import (
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/go-pg/pg/v10"
	"github.com/google/uuid"
)

var db *pg.DB

func Init(_db *pg.DB) {
	db = _db
}

func GetSubscriptions() ([]Subscription, error) {
	slog.Info("GetSubscriptions: fetching all subscriptions")
	subscriptions := []Subscription{}
	err := db.Model(&subscriptions).Select()
	if err != nil {
		slog.Error("GetSubscriptions: failed to fetch", "error", err)
		return nil, err
	}
	slog.Info("GetSubscriptions: fetched", "count", len(subscriptions))
	return subscriptions, nil
}

func CreateSubscription(
	name string,
	userID uuid.UUID,
	startDate,
	endDate time.Time,
	price int,
) (*Subscription, error) {
	slog.Info("CreateSubscription: creating", "name", name, "user_id", userID)
	sub := &Subscription{
		ID:        uuid.New(),
		Name:      name,
		UserID:    userID,
		DateStart: startDate,
		DateEnd:   endDate,
		Price:     price,
	}

	_, err := db.Model(sub).Insert()
	if err != nil {
		slog.Error("CreateSubscription: insert failed", "error", err)
		return nil, err
	}
	slog.Info("CreateSubscription: created", "id", sub.ID)
	return sub, nil
}

func GetSubscriptionByID(id uuid.UUID) (*Subscription, error) {
	slog.Info("GetSubscriptionByID: fetching", "id", id)
	sub := &Subscription{ID: id}

	err := db.Model(sub).WherePK().Select()
	if err != nil {
		slog.Error("GetSubscriptionByID: failed", "error", err)
		return nil, err
	}
	return sub, nil
}

func GetSubscriptionsByUser(userID uuid.UUID) ([]Subscription, error) {
	slog.Info("GetSubscriptionsByUser: fetching", "user_id", userID)
	var subscriptions []Subscription
	err := db.Model(&subscriptions).Where("user_id = ?", userID).Select()
	if err != nil {
		slog.Error("GetSubscriptionsByUser: failed", "error", err)
		return nil, err
	}
	return subscriptions, nil
}

func UpdateSubscription(
	id uuid.UUID,
	name *string,
	userID *uuid.UUID,
	dateStart *time.Time,
	dateEnd *time.Time,
	price *int,
) (*Subscription, error) {
	slog.Info("UpdateSubscription: updating", "id", id)
	q := `UPDATE subscriptions SET `
	args := []interface{}{}
	setParts := []string{}

	if name != nil {
		setParts = append(setParts, "name = ?")
		args = append(args, *name)
	}
	if userID != nil {
		setParts = append(setParts, "user_id = ?")
		args = append(args, *userID)
	}
	if dateStart != nil {
		setParts = append(setParts, "date_start = ?")
		args = append(args, *dateStart)
	}
	if dateEnd != nil {
		setParts = append(setParts, "date_end = ?")
		args = append(args, *dateEnd)
	}
	if price != nil {
		setParts = append(setParts, "price = ?")
		args = append(args, *price)
	}

	if len(setParts) == 0 {
		return nil, fmt.Errorf("no fields to update")
	}

	q += strings.Join(setParts, ", ") + ` WHERE id = ?`
	args = append(args, id)

	_, err := db.Exec(q, args...)
	if err != nil {
		slog.Error("UpdateSubscription: update failed", "error", err)
		return nil, err
	}
	slog.Info("UpdateSubscription: updated", "id", id)
	return GetSubscriptionByID(id)
}

func DeleteSubscription(id uuid.UUID) error {
	slog.Info("DeleteSubscription: deleting", "id", id)
	sub := &Subscription{
		ID: id,
	}

	_, err := db.
		Model(sub).
		WherePK().
		Delete()
	if err != nil {
		slog.Error("DeleteSubscription: delete failed", "error", err)
		return err
	}
	slog.Info("DeleteSubscription: deleted", "id", id)
	return nil
}

// SumByPeriod returns total cost of subscriptions for a given period (year, month),
// optionally filtered by userID and serviceName.
func SumByPeriod(year int, month time.Month, userID *uuid.UUID, serviceName *string) (int, error) {
	slog.Info("SumByPeriod: calculating", "year", year, "month", month)

	// First day of the month
	start := time.Date(year, month, 1, 0, 0, 0, 0, time.UTC)
	// First day of the next month
	end := start.AddDate(0, 1, 0)

	q := db.Model(&Subscription{}).
		ColumnExpr("COALESCE(SUM(price), 0) as total").
		Where("date_start < ? AND (date_end IS NULL OR date_end >= ?)", end, start)

	if userID != nil {
		q = q.Where("user_id = ?", *userID)
	}
	if serviceName != nil {
		q = q.Where("name ILIKE ?", "%"+*serviceName+"%")
	}

	var result struct {
		Total int `pg:"total"`
	}
	err := q.Select(&result)
	if err != nil {
		slog.Error("SumByPeriod: query failed", "error", err)
		return 0, err
	}
	slog.Info("SumByPeriod: calculated", "total", result.Total)
	return result.Total, nil
}

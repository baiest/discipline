package sqlite

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/baiest/discipline/internal/domain"
)

type notificationRepository struct{ db *sql.DB }

// NewNotificationRepository returns a SQLite-backed NotificationRepository.
func NewNotificationRepository(db *sql.DB) *notificationRepository {
	return &notificationRepository{db: db}
}

func (r *notificationRepository) Enqueue(ctx context.Context, userID int64, eventType string, payload string) error {
	_, err := r.db.ExecContext(ctx,
		`INSERT INTO notification_queue (user_id, event_type, payload, created_at)
		 VALUES (?, ?, ?, ?)`,
		userID, eventType, payload, fmtTime(time.Now().UTC()))
	if err != nil {
		return fmt.Errorf("enqueue notification: %w", err)
	}
	return nil
}

func (r *notificationRepository) FetchPending(ctx context.Context, limit int) ([]*domain.NotificationEvent, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT id, user_id, event_type, payload, created_at
		 FROM notification_queue
		 WHERE delivered = 0
		 ORDER BY created_at ASC
		 LIMIT ?`, limit)
	if err != nil {
		return nil, fmt.Errorf("fetch pending notifications: %w", err)
	}
	defer rows.Close()

	var events []*domain.NotificationEvent
	for rows.Next() {
		e := &domain.NotificationEvent{}
		if err := rows.Scan(&e.ID, &e.UserID, &e.EventType, &e.Payload, &e.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan notification: %w", err)
		}
		events = append(events, e)
	}
	return events, rows.Err()
}

func (r *notificationRepository) MarkDelivered(ctx context.Context, ids []int64) error {
	if len(ids) == 0 {
		return nil
	}
	placeholders := make([]string, len(ids))
	args := make([]any, len(ids))
	for i, id := range ids {
		placeholders[i] = "?"
		args[i] = id
	}
	query := fmt.Sprintf(
		`UPDATE notification_queue SET delivered = 1 WHERE id IN (%s)`,
		strings.Join(placeholders, ","))
	_, err := r.db.ExecContext(ctx, query, args...)
	return err
}

func (r *notificationRepository) Cleanup(ctx context.Context, olderThan time.Time) error {
	_, err := r.db.ExecContext(ctx,
		`DELETE FROM notification_queue WHERE delivered = 1 AND created_at < ?`,
		fmtTime(olderThan))
	return err
}

package notifier

import (
	"context"
	"encoding/json"
	"fmt"
	"log"

	"github.com/baiest/discipline/internal/domain"
	"github.com/baiest/discipline/internal/repository"
)

// QueueNotifier inserts notification events into the SQLite notification_queue
// table for later delivery via the API's WebSocket poller.
type QueueNotifier struct {
	repo repository.NotificationRepository
}

// NewQueueNotifier creates a QueueNotifier backed by the given repository.
func NewQueueNotifier(repo repository.NotificationRepository) *QueueNotifier {
	return &QueueNotifier{repo: repo}
}

func (n *QueueNotifier) Notify(ctx context.Context, userID int64, eventType domain.NotificationEventType, payload map[string]any) error {
	data, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("marshal notification payload: %w", err)
	}
	if err := n.repo.Enqueue(ctx, userID, string(eventType), string(data)); err != nil {
		log.Printf("notifier: enqueue %s for user %d: %v", eventType, userID, err)
		return err
	}
	return nil
}

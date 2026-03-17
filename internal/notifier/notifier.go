package notifier

import (
	"context"

	"github.com/baiest/discipline/internal/domain"
)

// Notifier sends real-time notification events to connected clients.
type Notifier interface {
	Notify(ctx context.Context, userID int64, eventType domain.NotificationEventType, payload map[string]any) error
}

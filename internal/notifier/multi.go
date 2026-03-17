package notifier

import (
	"context"
	"log"

	"github.com/baiest/discipline/internal/domain"
)

// MultiNotifier fans out notifications to multiple Notifier implementations.
type MultiNotifier struct {
	notifiers []Notifier
}

// NewMultiNotifier creates a MultiNotifier that dispatches to all given notifiers.
func NewMultiNotifier(notifiers ...Notifier) *MultiNotifier {
	return &MultiNotifier{notifiers: notifiers}
}

func (m *MultiNotifier) Notify(ctx context.Context, userID int64, eventType domain.NotificationEventType, payload map[string]any) error {
	var firstErr error
	for _, n := range m.notifiers {
		if err := n.Notify(ctx, userID, eventType, payload); err != nil {
			log.Printf("multi notifier: %v", err)
			if firstErr == nil {
				firstErr = err
			}
		}
	}
	return firstErr
}

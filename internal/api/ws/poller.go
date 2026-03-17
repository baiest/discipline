package ws

import (
	"context"
	"encoding/json"
	"log"
	"time"

	"github.com/baiest/discipline/internal/repository"
)

const (
	pollInterval    = 2 * time.Second
	cleanupInterval = 5 * time.Minute
	cleanupMaxAge   = 1 * time.Hour
	fetchLimit      = 100
)

// Poller periodically fetches pending notifications from the queue and
// delivers them to connected WebSocket clients via the Hub.
type Poller struct {
	hub      *Hub
	notifRepo repository.NotificationRepository
}

// NewPoller creates a Poller.
func NewPoller(hub *Hub, notifRepo repository.NotificationRepository) *Poller {
	return &Poller{hub: hub, notifRepo: notifRepo}
}

// Run starts the polling loop. Blocks until ctx is cancelled.
func (p *Poller) Run(ctx context.Context) {
	pollTicker := time.NewTicker(pollInterval)
	cleanupTicker := time.NewTicker(cleanupInterval)
	defer pollTicker.Stop()
	defer cleanupTicker.Stop()

	for {
		select {
		case <-pollTicker.C:
			p.poll(ctx)
		case <-cleanupTicker.C:
			p.cleanup(ctx)
		case <-ctx.Done():
			return
		}
	}
}

func (p *Poller) poll(ctx context.Context) {
	events, err := p.notifRepo.FetchPending(ctx, fetchLimit)
	if err != nil {
		log.Printf("[ws poller] fetch pending: %v", err)
		return
	}

	var delivered []int64
	for _, ev := range events {
		payload := map[string]any{
			"id":         ev.ID,
			"event_type": string(ev.EventType),
			"payload":    json.RawMessage(ev.Payload),
			"created_at": ev.CreatedAt.Format(time.RFC3339),
		}
		data, err := json.Marshal(payload)
		if err != nil {
			log.Printf("[ws poller] marshal event %d: %v", ev.ID, err)
			continue
		}
		if sent := p.hub.Send(ev.UserID, data); sent > 0 {
			delivered = append(delivered, ev.ID)
		}
	}

	if len(delivered) > 0 {
		if err := p.notifRepo.MarkDelivered(ctx, delivered); err != nil {
			log.Printf("[ws poller] mark delivered: %v", err)
		}
	}
}

func (p *Poller) cleanup(ctx context.Context) {
	cutoff := time.Now().UTC().Add(-cleanupMaxAge)
	if err := p.notifRepo.Cleanup(ctx, cutoff); err != nil {
		log.Printf("[ws poller] cleanup: %v", err)
	}
}

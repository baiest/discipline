package domain

import "time"

// Plan defines a subscription tier with its resource limits.
type Plan struct {
	ID               int64
	Slug             string // "free", "pro", "team"
	Name             string
	MaxTasks         int // 0 = unlimited
	MaxHabits        int
	MaxPomodoros     int // daily cap; 0 = unlimited
	PriceMonthly     int // cents (e.g. 999 = $9.99); 0 = free
	IsActive         bool
	CreatedAt        time.Time
	UpdatedAt        time.Time
}

// Subscription links a user to a plan with billing dates.
type Subscription struct {
	ID        int64
	UserID    int64
	PlanID    int64
	Status    SubscriptionStatus
	StartDate time.Time
	EndDate   *time.Time // nil = ongoing
	CreatedAt time.Time
	UpdatedAt time.Time
}

// SubscriptionStatus represents the lifecycle of a subscription.
type SubscriptionStatus string

const (
	SubscriptionActive    SubscriptionStatus = "active"
	SubscriptionCancelled SubscriptionStatus = "cancelled"
	SubscriptionExpired   SubscriptionStatus = "expired"
)

// QuotaUsage tracks how much of a plan's limits a user has consumed today.
type QuotaUsage struct {
	UserID         int64
	TaskCount      int
	HabitCount     int
	PomodoroCount  int
	Date           string // YYYY-MM-DD
}

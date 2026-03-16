package domain

import "time"

// Role groups a set of permissions under a name.
type Role struct {
	ID        int64
	Slug      string // "admin", "user", "moderator"
	Name      string
	CreatedAt time.Time
}

// Permission represents a single action that can be granted.
type Permission struct {
	ID   int64
	Slug string // "tasks.create", "habits.create", "admin.users"
	Name string
}

// RolePermission is the many-to-many link between roles and permissions.
type RolePermission struct {
	RoleID       int64
	PermissionID int64
}

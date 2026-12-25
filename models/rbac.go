package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"
)

type Role struct {
	model.Model

	ID          int64     `json:"id"`
	Name        string    `json:"name"`
	Description *string   `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type Permission struct {
	model.Model

	ID          int64     `json:"id"`
	Name        string    `json:"name"`
	Description *string   `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type RolePermission struct {
	RoleID       int64 `json:"role_id"`
	PermissionID int64 `json:"permission_id"`
}

type UserRole struct {
	UserID    int64      `json:"user_id"`
	RoleID    int64      `json:"role_id"`
	CreatedAt *time.Time `json:"created_at"`
}

func HasPermission(ctx context.Context, userID int64, permission string) (bool, error) {
	count, err := db.SelectOne[int64](ctx, `
		SELECT COUNT(*)
		FROM user_roles ur
		JOIN roles r ON r.id = ur.role_id
		LEFT JOIN role_permissions rp ON rp.role_id = r.id
		LEFT JOIN permissions p ON p.id = rp.permission_id
		WHERE ur.user_id = ?
		  AND (r.name IN ('superadmin', 'Superadmin', 'admin') OR p.name = ?)
	`, userID, permission)
	if err != nil {
		return false, err
	}

	return count > 0, nil
}

func HasAnyPermission(ctx context.Context, userID int64, permissions ...string) (bool, error) {
	for _, p := range permissions {
		ok, err := HasPermission(ctx, userID, p)
		if err != nil {
			return false, err
		}
		if ok {
			return true, nil
		}
	}

	return false, nil
}

func CanPermission(permission string) auth.Ability[User] {
	return func(ctx context.Context, user *User) error {
		allowed, err := HasPermission(ctx, user.ID, permission)
		if err != nil {
			return err
		}

		return auth.Allow(allowed)
	}
}

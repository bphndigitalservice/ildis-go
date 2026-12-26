package actions

import (
	"context"
	"fmt"
	"strings"

	"github.com/spatie/laravel-permission-go"
	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/models"
)

type NewUser struct {
	Username string
	Name     string
	Email    string
	Password string
	RoleID   int64
	RoleName string
}

func CreateUser(ctx context.Context, in NewUser) (*models.User, error) {
	username := strings.TrimSpace(in.Username)
	name := strings.TrimSpace(in.Name)
	if name == "" {
		name = username
	}

	hashed, err := hash.Make(ctx, in.Password)
	if err != nil {
		return nil, err
	}

	user := models.User{
		Username: username,
		Name:     name,
		Password: hashed,
		Status:   models.UserStatusActive,
	}
	if email := strings.TrimSpace(in.Email); email != "" {
		user.Email = &email
	}

	if err := model.Create(ctx, &user); err != nil {
		return nil, err
	}

	if err := assignUserRole(ctx, &user, in.RoleID, in.RoleName); err != nil {
		return nil, err
	}

	return &user, nil
}

func assignUserRole(ctx context.Context, user *models.User, roleID int64, roleName string) error {
	registrar := permission.From(ctx)
	if roleID > 0 {
		return permission.AssignRole(ctx, user, permission.ID(roleID))
	}

	name := strings.TrimSpace(roleName)
	if name == "" {
		return nil
	}

	role, err := registrar.FindOrCreateRole(ctx, name, models.PermissionGuard)
	if err != nil {
		return fmt.Errorf("assign role: %w", err)
	}

	if err := permission.AssignRole(ctx, user, permission.FromModel(role)); err != nil {
		return fmt.Errorf("assign role: %w", err)
	}

	return nil
}

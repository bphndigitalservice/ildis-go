package actions

import (
	"context"
	"fmt"
	"strings"

	"go.laravel.com/db"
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

	roleID := in.RoleID
	if roleID == 0 && strings.TrimSpace(in.RoleName) != "" {
		role, _, err := model.FirstOrCreate[models.Role](ctx, db.Values{
			"name": strings.TrimSpace(in.RoleName),
		}, nil)
		if err != nil {
			return nil, err
		}
		roleID = role.ID
	}
	if roleID > 0 {
		if err := db.Table("user_roles").Insert(ctx, db.Values{
			"user_id": user.ID,
			"role_id": roleID,
		}); err != nil {
			return nil, fmt.Errorf("assign role: %w", err)
		}
	}

	return &user, nil
}

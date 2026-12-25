package commands

import (
	"context"
	"errors"
	"flag"
	"strings"

	"go.laravel.com/console"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"golang.org/x/crypto/bcrypt"

	"app/models"
)

type UserCreate struct {
	username string
	name     string
	email    string
	password string
	role     string
}

func (*UserCreate) Name() string        { return "user:create" }
func (*UserCreate) Description() string { return "Create an admin/staff user non-interactively" }

func (u *UserCreate) Flags(flags *flag.FlagSet) {
	flags.StringVar(&u.username, "username", "", "Unique login username (required)")
	flags.StringVar(&u.name, "name", "", "Display name (defaults to username)")
	flags.StringVar(&u.email, "email", "", "Optional email address")
	flags.StringVar(&u.password, "password", "", "Plaintext password (required)")
	flags.StringVar(&u.role, "role", "", "Optional role name to assign (created if missing)")
}

func (u *UserCreate) Run(ctx context.Context, c *console.Console) error {
	username := strings.TrimSpace(u.username)
	if username == "" || u.password == "" {
		return errors.New("--username and --password are required")
	}

	name := strings.TrimSpace(u.name)
	if name == "" {
		name = username
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(u.password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	var emailPtr *string
	if e := strings.TrimSpace(u.email); e != "" {
		emailPtr = &e
	}

	user := models.User{
		Username: username,
		Name:     name,
		Email:    emailPtr,
		Password: string(hash),
		Status:   models.UserStatusActive,
	}
	if err := model.Create(ctx, &user); err != nil {
		return err
	}

	if roleName := strings.TrimSpace(u.role); roleName != "" {
		role, err := model.Query[models.Role]().WhereEq("name", roleName).First(ctx)
		if err != nil {
			role = models.Role{Name: roleName}
			if err := model.Create(ctx, &role); err != nil {
				return err
			}
		}
		if err := db.Table("user_roles").Insert(ctx, db.Values{
			"user_id": user.ID,
			"role_id": role.ID,
		}); err != nil {
			return err
		}
	}

	c.Successf("Created user %q (id=%d).", user.Username, user.ID)
	return nil
}

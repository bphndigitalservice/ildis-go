package commands

import (
	"context"
	"errors"
	"flag"
	"strings"

	"go.laravel.com/console"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"app/actions"
	"app/models"
)

type UserCreate struct {
	username string
	name     string
	email    string
	password string
	role     string
}

func (*UserCreate) Name() string { return "user:create" }
func (*UserCreate) Description() string {
	return "Create an admin/staff user non-interactively"
}

func (u *UserCreate) Flags(flags *flag.FlagSet) {
	flags.StringVar(&u.username, "username", "", "Unique login username (required)")
	flags.StringVar(&u.name, "name", "", "Display name (defaults to username)")
	flags.StringVar(&u.email, "email", "", "Optional email address")
	flags.StringVar(&u.password, "password", "", "Plaintext password (required)")
	flags.StringVar(&u.role, "role", "", "Optional role name to assign (created if missing)")
}

type userCreateInput struct {
	Username string
	Email    string
	Password string
}

func (in *userCreateInput) Rules() validation.Rules {
	fields := []validation.FieldRules{
		rule.Field(&in.Username, rule.Required, rule.Min(2), rule.Max(255), model.Unique[models.User]().IgnoreCase()),
		rule.Field(&in.Password, rule.Required, rule.Min(8)),
	}
	if strings.TrimSpace(in.Email) != "" {
		fields = append(fields, rule.Field(&in.Email, rule.Email, rule.Max(255), model.Unique[models.User]("email")))
	}
	return validation.For(in, fields...)
}

func (u *UserCreate) Run(ctx context.Context, c *console.Console) error {
	in := userCreateInput{
		Username: strings.TrimSpace(u.username),
		Email:    strings.TrimSpace(u.email),
		Password: u.password,
	}
	failed, err := validation.Validate(ctx, &in)
	if err != nil {
		return err
	}
	if len(failed) > 0 {
		return errors.New("username, email, and password must be valid")
	}

	user, err := actions.CreateUser(ctx, actions.NewUser{
		Username: in.Username,
		Name:     strings.TrimSpace(u.name),
		Email:    in.Email,
		Password: in.Password,
		RoleName: strings.TrimSpace(u.role),
	})
	if err != nil {
		return err
	}

	c.Successf("Created user %q (id=%d).", user.Username, user.ID)
	return nil
}

package models

import (
	"context"
	"strconv"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/model"
)

const (
	UserStatusDisabled int16 = 0
	UserStatusActive   int16 = 10
)

type User struct {
	model.Model

	ID              int64      `json:"id"`
	Username        string     `json:"username"`
	Name            string     `json:"name"`
	Email           *string    `json:"email"`
	EmailVerifiedAt *time.Time `json:"email_verified_at"`
	Password        string     `json:"-"`
	RememberToken   *string    `json:"-"`
	Status          int16      `json:"status"`
	SuspendedUntil  *time.Time `json:"suspended_until"`
	AvatarPath      *string    `json:"avatar_path"`
	UpdatedBy       *int64     `json:"updated_by"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

var _ auth.Authenticatable = User{}

func (u User) AuthIdentifier() string {
	return strconv.FormatInt(u.ID, 10)
}

func (u User) AuthPassword() string {
	return u.Password
}

func (u User) AuthRememberToken() string {
	if u.RememberToken == nil {
		return ""
	}

	return *u.RememberToken
}

func (u *User) IsActive(now time.Time) bool {
	if u == nil || u.Status != UserStatusActive {
		return false
	}
	if u.SuspendedUntil != nil && u.SuspendedUntil.After(now) {
		return false
	}

	return true
}

func (u *User) HasPermission(ctx context.Context, name string) (bool, error) {
	return HasPermission(ctx, u, name)
}

func CurrentUser(ctx context.Context) *User {
	return auth.User[User](ctx)
}

func CurrentUserID(ctx context.Context) *int64 {
	u := CurrentUser(ctx)
	if u == nil {
		return nil
	}
	id := u.ID
	return &id
}

type Users struct {
	auth.ModelUsers[User]
}

func activeUserQuery(ctx context.Context) *model.Builder[User] {
	now := date.Now(ctx)

	return model.Query[User]().
		WhereEq("status", UserStatusActive).
		WhereRaw("(suspended_until IS NULL OR suspended_until <= ?)", now)
}

func (Users) Find(ctx context.Context, id string) (*User, error) {
	user, err := activeUserQuery(ctx).Find(ctx, id)

	return auth.Found(&user, err)
}

func (Users) FindForLogin(ctx context.Context, username string) (*User, error) {
	user, err := activeUserQuery(ctx).WhereEq("username", username).First(ctx)

	return auth.Found(&user, err)
}

func (Users) FindByEmail(ctx context.Context, email string) (*User, error) {
	user, err := activeUserQuery(ctx).WhereEq("email", email).First(ctx)

	return auth.Found(&user, err)
}

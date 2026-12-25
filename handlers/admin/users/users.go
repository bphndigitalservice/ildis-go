package users

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
	"golang.org/x/crypto/bcrypt"

	"app/models"
)

type CreateUserForm struct {
	Username string `json:"username"`
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
	RoleID   int64  `json:"role_id"`
}

func (f *CreateUserForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Username, rule.Required, rule.Max(100)),
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Password, rule.Required, rule.Min(8)),
	)
}

func Index(r *web.Request) *web.Response {
	ctx := r.Context()
	usersList, err := model.Query[models.User]().OrderByDesc("id").Limit(100).Get(ctx)
	if err != nil {
		return web.Fail(err)
	}
	roles, _ := model.Query[models.Role]().OrderBy("name").Get(ctx)
	permissions, _ := model.Query[models.Permission]().OrderBy("name").Get(ctx)

	return inertia.Render("admin/users/Index", inertia.Props{
		"users":       usersList,
		"roles":       roles,
		"permissions": permissions,
	})
}

func Store(r *web.Request) *web.Response {
	in, err := r.Validate[CreateUserForm]()
	if err != nil {
		return web.Fail(err)
	}
	ctx := r.Context()
	hash, err := bcrypt.GenerateFromPassword([]byte(in.Password), bcrypt.DefaultCost)
	if err != nil {
		return web.Fail(err)
	}
	now := time.Now()
	user := models.User{
		Username:  strings.TrimSpace(in.Username),
		Name:      strings.TrimSpace(in.Name),
		Password:  string(hash),
		Status:    models.UserStatusActive,
		CreatedAt: now,
		UpdatedAt: now,
	}
	if e := strings.TrimSpace(in.Email); e != "" {
		user.Email = &e
	}
	if err := model.Create(ctx, &user); err != nil {
		return web.Fail(err)
	}
	if in.RoleID > 0 {
		_ = db.Table("user_roles").Insert(ctx, db.Values{
			"user_id": user.ID,
			"role_id": in.RoleID,
		})
	}
	return web.Redirect("/admin/users")
}

func ToggleStatus(r *web.Request) *web.Response {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	user, err := model.Find[models.User](r.Context(), id)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	if user.Status == models.UserStatusActive {
		user.Status = models.UserStatusDisabled
	} else {
		user.Status = models.UserStatusActive
	}
	user.UpdatedAt = time.Now()
	if err := model.Save(r.Context(), &user); err != nil {
		return web.Fail(err)
	}
	return web.Redirect("/admin/users")
}

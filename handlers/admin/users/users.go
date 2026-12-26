package users

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/spatie/laravel-permission-go"
	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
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
	fields := []validation.FieldRules{
		rule.Field(&f.Username, rule.Required, rule.Min(2), rule.Max(255), model.Unique[models.User]().IgnoreCase()),
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Password, rule.Required, rule.Min(8)),
	}
	if strings.TrimSpace(f.Email) != "" {
		fields = append(fields, rule.Field(&f.Email, rule.Email, rule.Max(255), model.Unique[models.User]("email")))
	}
	if f.RoleID > 0 {
		fields = append(fields, rule.Field(&f.RoleID, model.Exists[permission.Role]("id")))
	}

	return validation.For(f, fields...)
}

func Index(r *web.Request) *web.Response {
	usersList, err := model.Query[models.User]().OrderByDesc("id").Limit(100).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	roles, _ := model.Query[permission.Role]().OrderBy("name").Get(r)
	permissions, _ := model.Query[permission.Permission]().OrderBy("name").Get(r)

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

	if _, err := actions.CreateUser(r, actions.NewUser{
		Username: in.Username,
		Name:     in.Name,
		Email:    in.Email,
		Password: in.Password,
		RoleID:   in.RoleID,
	}); err != nil {
		return web.Fail(err)
	}

	return web.Redirect("/admin/users")
}

func ToggleStatus(r *web.Request) *web.Response {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	user, err := model.Find[models.User](r, id)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	if user.Status == models.UserStatusActive {
		user.Status = models.UserStatusDisabled
	} else {
		user.Status = models.UserStatusActive
	}
	user.UpdatedAt = date.Now(r)
	if current := models.CurrentUser(r); current != nil {
		user.UpdatedBy = &current.ID
	}
	if err := model.Save(r, &user); err != nil {
		return web.Fail(err)
	}
	return web.Redirect("/admin/users")
}

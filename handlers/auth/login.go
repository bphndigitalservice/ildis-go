package auth

import (
	"strconv"

	"github.com/spatie/laravel-permission-go"
	laravelauth "go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/rate"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type LoginForm struct {
	Username string `json:"username"`
	Password string `json:"password"`
	Remember bool   `json:"remember"`
}

func (f *LoginForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Username, rule.Required, rule.Max(255)),
		rule.Field(&f.Password, rule.Required),
	)
}

func Create(r *web.Request) *web.Response {
	return inertia.Render("auth/Login", inertia.Props{})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[LoginForm]()
	if err != nil {
		return web.Fail(err)
	}

	if err := laravelauth.AttemptThrottled(r, form.Username, form.Password, form.Remember, rate.PerMinute(10)); err != nil {
		return web.Fail(err)
	}

	return laravelauth.RedirectIntended("/admin")
}

func Destroy(r *web.Request) *web.Response {
	if err := laravelauth.Logout(r); err != nil {
		return web.Fail(err)
	}

	return web.Redirect("/login")
}

func RequirePermission(name string) web.Middleware {
	return permission.Authorize(resolvePermissionSubject).Permissions(permission.Name(name))
}

func resolvePermissionSubject(r *web.Request) (*permission.Subject, error) {
	user := models.CurrentUser(r)
	if user == nil {
		return nil, nil
	}

	return &permission.Subject{
		Type:  model.MorphName[models.User](),
		ID:    strconv.FormatInt(user.ID, 10),
		Guard: models.PermissionGuard,
	}, nil
}

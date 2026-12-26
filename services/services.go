package services

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/config"
)

type Services struct {
	SetupWizardEnabled bool
}

func New(env *config.Env, app *laravel.App) Services {
	return Services{
		SetupWizardEnabled: env.Bool("APP_SETUP_WIZARD", false),
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}

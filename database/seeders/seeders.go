package seeders

import (
	"context"

	laravel "go.laravel.com"

	"app/database/factories"
	"app/models"
)

var All = []laravel.Seeder{
	{Name: "database", Run: database, WithoutEvents: true},
}

func database(ctx context.Context) error {
	// _, err := factories.User.CreateMany(ctx, 10)

	email := "test@example.com"
	_, err := factories.User.Create(ctx, func(user *models.User) {
		user.Username = "admin"
		user.Name = "Test User"
		user.Email = &email
	})

	return err
}

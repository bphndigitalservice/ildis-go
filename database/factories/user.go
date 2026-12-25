package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var User = factory.New(func(fake *factory.Faker) models.User {
	email := fake.Unique().Email()

	return models.User{
		Username:        fake.Unique().UserName(),
		Name:            fake.Name(),
		Email:           &email,
		EmailVerifiedAt: new(fake.Now()),
		Password:        fake.Password(),
		Status:          models.UserStatusActive,
	}
})

func Unverified(_ *factory.Faker, user *models.User) {
	user.EmailVerifiedAt = nil
}

package seeders

import laravel "go.laravel.com"

var All = []laravel.Seeder{
	{Name: "legacy", Run: legacy, WithoutEvents: true},
}

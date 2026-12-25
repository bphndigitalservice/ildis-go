package commands

import laravel "go.laravel.com"

var All = []laravel.Command{
	&Inspire{},
	&MigrateDB{},
	&MigrateFiles{},
	&MigrateAll{},
	&FeedGenerate{},
	&FeedExport{},
	&VisitorAggregate{},
	&DocumentBackfillSlugs{},
	&DocumentNormalizeSlugs{},
	&UserCreate{},
}

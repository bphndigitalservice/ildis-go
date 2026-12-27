package main

import (
	_ "embed"

	laravel "go.laravel.com"

	"app/bootstrap"
)

//go:embed .release-please-manifest.json
var releaseManifest []byte

func init() {
	bootstrap.SetReleaseManifest(releaseManifest)
}

func main() {
	laravel.Run(bootstrap.Options())
}

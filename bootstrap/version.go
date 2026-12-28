package bootstrap

import (
	"encoding/json"
	"strings"
)

// Version can be overridden at link time via -ldflags="-X 'app/bootstrap.Version=vX.Y.Z'".
var Version string

var manifestVersion string

// SetReleaseManifest parses the embedded .release-please-manifest.json bytes from main.
func SetReleaseManifest(data []byte) {
	if len(data) == 0 {
		manifestVersion = ""
		return
	}
	var manifest map[string]string
	if err := json.Unmarshal(data, &manifest); err != nil {
		manifestVersion = ""
		return
	}
	manifestVersion = normalizeVersion(manifest["."])
}

// CurrentVersion returns the installed application version, preferring ldflags,
// then the embedded release-please manifest, falling back to "dev".
func CurrentVersion() string {
	if v := normalizeVersion(Version); v != "" {
		return v
	}
	if manifestVersion != "" {
		return manifestVersion
	}
	return "dev"
}

func normalizeVersion(raw string) string {
	v := strings.TrimSpace(raw)
	if v == "" {
		return ""
	}
	if v[0] >= '0' && v[0] <= '9' {
		return "v" + v
	}
	return v
}

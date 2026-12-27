package bootstrap

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

// Version can be overridden at link time via -ldflags="-X 'app/bootstrap.Version=vX.Y.Z'".
var Version string

var (
	versionMu       sync.RWMutex
	releaseManifest []byte
	cachedVersion   string
)

// SetReleaseManifest stores the embedded .release-please-manifest.json bytes from main.
func SetReleaseManifest(data []byte) {
	versionMu.Lock()
	releaseManifest = data
	cachedVersion = ""
	versionMu.Unlock()
}

// CurrentVersion returns the installed application version, preferring ldflags,
// then the embedded or on-disk release-please manifest, falling back to "dev".
func CurrentVersion() string {
	if v := normalizeVersion(Version); v != "" {
		return v
	}

	versionMu.RLock()
	if cachedVersion != "" {
		v := cachedVersion
		versionMu.RUnlock()
		return v
	}
	manifest := releaseManifest
	versionMu.RUnlock()

	resolved := parseManifestVersion(manifest)
	if resolved == "" {
		resolved = readManifestFromDisk()
	}
	if resolved == "" {
		resolved = "dev"
	}

	versionMu.Lock()
	cachedVersion = resolved
	versionMu.Unlock()
	return resolved
}

func readManifestFromDisk() string {
	dir, err := os.Getwd()
	if err != nil {
		return ""
	}

	for range 4 {
		data, err := os.ReadFile(filepath.Join(dir, ".release-please-manifest.json"))
		if err == nil {
			if v := parseManifestVersion(data); v != "" {
				return v
			}
		}

		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}

	return ""
}

func parseManifestVersion(data []byte) string {
	if len(data) == 0 {
		return ""
	}

	var manifest map[string]string
	if err := json.Unmarshal(data, &manifest); err != nil {
		return ""
	}

	return normalizeVersion(manifest["."])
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

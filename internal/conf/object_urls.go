package conf

import (
	"fmt"
	"net/url"
	"path"
	"strings"
)

// MigrationObjectURLBases returns exact URL prefixes, each ending in a slash.
// Storage path prefixes are significant (for example /oss/site/ on LocalOSS).
func MigrationObjectURLBases() ([]string, error) {
	base := GetOssDomain()
	extra := []string{base}
	if strings.HasPrefix(base, "https://") {
		extra = append(extra, "http://"+strings.TrimPrefix(base, "https://"))
	}
	return validateObjectURLBases(append(extra, ObjectStorage.LegacyURLBases...))
}

func validateObjectURLBases(raw []string) ([]string, error) {
	result := make([]string, 0, len(raw))
	for _, value := range raw {
		u, err := url.ParseRequestURI(value)
		if err != nil || u.Hostname() == "" || u.User != nil ||
			(u.Scheme != "http" && u.Scheme != "https") ||
			!strings.HasSuffix(value, "/") || strings.ContainsAny(value, "?#%\\") ||
			path.Clean(u.Path)+"/" != u.Path && u.Path != "/" {
			return nil, fmt.Errorf("ObjectStorage.legacy_url_bases: expected an exact http(s) storage base ending in /")
		}
		result = append(result, value)
	}
	return result, nil
}

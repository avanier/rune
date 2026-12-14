package unleashed

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

var nonVersionChars = regexp.MustCompile(`[^0-9.]+`)

// NormalizeVersion turns controller version fields into a dotted version string.
// Prefers a full version attribute when present, otherwise joins version-num and build-num.
func NormalizeVersion(version, versionNum, buildNum string) string {
	if v := normalizeOne(version); v != "" {
		return v
	}
	vn := strings.TrimSpace(versionNum)
	bn := strings.TrimSpace(buildNum)
	switch {
	case vn != "" && bn != "":
		return normalizeOne(vn + "." + bn)
	case vn != "":
		return normalizeOne(vn)
	default:
		return ""
	}
}

func normalizeOne(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return ""
	}
	// "200.15.6.212 build 27" -> "200.15.6.212.27"
	s = strings.ReplaceAll(strings.ToLower(s), "build", ".")
	s = nonVersionChars.ReplaceAllString(s, ".")
	s = strings.Trim(s, ".")
	for strings.Contains(s, "..") {
		s = strings.ReplaceAll(s, "..", ".")
	}
	return s
}

// ParseFloat parses a controller numeric attribute.
// Empty values and "N/A" return ok=false.
func ParseFloat(s string) (float64, bool) {
	s = strings.TrimSpace(s)
	if s == "" || strings.EqualFold(s, "n/a") || strings.EqualFold(s, "na") {
		return 0, false
	}
	// Percentages sometimes arrive with a trailing %.
	s = strings.TrimSuffix(s, "%")
	v, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0, false
	}
	return v, true
}

// ParseBoolish treats common Unleashed truthy strings as 1.0.
func ParseBoolish(s string) (float64, bool) {
	s = strings.TrimSpace(strings.ToLower(s))
	switch s {
	case "":
		return 0, false
	case "1", "true", "yes", "up", "enabled", "online", "run":
		return 1, true
	case "0", "false", "no", "down", "disabled", "offline":
		return 0, true
	default:
		if v, ok := ParseFloat(s); ok {
			if v != 0 {
				return 1, true
			}
			return 0, true
		}
		return 0, false
	}
}

// MustFloat is like ParseFloat but returns 0 when missing (for optional ratios).
func MustFloat(s string) float64 {
	v, _ := ParseFloat(s)
	return v
}

// FormatVersionError builds a firmware mismatch error.
func FormatVersionError(reported, expected string) error {
	return fmt.Errorf("firmware %q does not match expected %q", reported, expected)
}

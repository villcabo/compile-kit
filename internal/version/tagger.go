package version

import "strings"

// IsProd returns true if the env name is "prod" or "production" (case-insensitive).
func IsProd(envName string) bool {
	lower := strings.ToLower(envName)
	return lower == "prod" || lower == "production"
}

// GenerateTags returns the list of Docker tags to apply based on env and version.
//
// Non-prod: returns [baseTag, baseTag+"-"+shortCommit]   (e.g. ["latest", "latest-a1b2c3d"])
// Prod:     returns [version, version+"-"+shortCommit]   (e.g. ["1.2.3", "1.2.3-a1b2c3d"])
//
// baseTag defaults to "latest" if empty (only applies to non-prod).
// If shortCommit is empty, the commit-suffixed tag is omitted.
func GenerateTags(envName, baseTag, version, shortCommit string) []string {
	if IsProd(envName) {
		return buildTagPair(version, shortCommit)
	}

	base := baseTag
	if base == "" {
		base = "latest"
	}
	return buildTagPair(base, shortCommit)
}

// buildTagPair returns [primary] or [primary, primary+"-"+suffix] depending on
// whether suffix is non-empty.
func buildTagPair(primary, suffix string) []string {
	if suffix == "" {
		return []string{primary}
	}
	return []string{primary, primary + "-" + suffix}
}

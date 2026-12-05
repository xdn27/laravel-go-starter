package browsersessions

import "strings"

// describe turns a User-Agent header into a browser and platform name. Order matters: Edge and Opera
// also claim to be Chrome, and Chrome also claims to be Safari.
func describe(userAgent string) (browser, platform string, mobile bool) {
	browser = firstMatch(userAgent, "Browser tidak dikenal",
		"Edg/", "Edge", "OPR/", "Opera", "Firefox/", "Firefox", "Chrome/", "Chrome", "Safari/", "Safari")
	platform = firstMatch(userAgent, "Perangkat tidak dikenal",
		"iPhone", "iOS", "iPad", "iPadOS", "Android", "Android", "Windows", "Windows",
		"Mac OS X", "macOS", "CrOS", "ChromeOS", "Linux", "Linux")
	mobile = strings.Contains(userAgent, "Mobile") || strings.Contains(userAgent, "iPhone")

	return browser, platform, mobile
}

// firstMatch walks pairs of (needle, name) and returns the name of the first needle found.
func firstMatch(s, fallback string, pairs ...string) string {
	for i := 0; i+1 < len(pairs); i += 2 {
		if strings.Contains(s, pairs[i]) {
			return pairs[i+1]
		}
	}

	return fallback
}

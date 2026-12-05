package browsersessions

import "testing"

func TestDescribe(t *testing.T) {
	tests := []struct {
		agent, browser, platform string
		mobile                   bool
	}{
		{"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/140.0 Safari/537.36 Edg/140.0", "Edge", "Windows", false},
		{"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/18.0 Safari/605.1.15", "Safari", "macOS", false},
		{"Mozilla/5.0 (iPhone; CPU iPhone OS 18_0 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/18.0 Mobile/15E148 Safari/604.1", "Safari", "iOS", true},
		{"Mozilla/5.0 (Linux; Android 15) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/140.0 Mobile Safari/537.36", "Chrome", "Android", true},
		{"Mozilla/5.0 (X11; Linux x86_64; rv:140.0) Gecko/20100101 Firefox/140.0", "Firefox", "Linux", false},
		{"", "Browser tidak dikenal", "Perangkat tidak dikenal", false},
	}

	for _, test := range tests {
		browser, platform, mobile := describe(test.agent)
		if browser != test.browser || platform != test.platform || mobile != test.mobile {
			t.Errorf("describe(%q) = %q, %q, %v; want %q, %q, %v", test.agent, browser, platform, mobile, test.browser, test.platform, test.mobile)
		}
	}
}

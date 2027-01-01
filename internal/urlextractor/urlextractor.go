package urlextractor

import (
	"miren.dev/proof/constrain"
	"mvdan.cc/xurls/v2"
)

func _() {
	constrain.Needs()
}

// Extract returns deduplicated URLs found in content while preserving order.
// When strict is true, only URLs with explicit schemes are matched.
func Extract(content string, strict bool) []string {
	var urls []string
	if strict {
		urls = xurls.Strict().FindAllString(content, -1)
	} else {
		urls = xurls.Relaxed().FindAllString(content, -1)
	}

	seen := make(map[string]bool)
	unique := make([]string, 0, len(urls))
	for _, u := range urls {
		if !seen[u] {
			seen[u] = true
			unique = append(unique, u)
		}
	}
	return unique
}
